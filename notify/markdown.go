package notify

import (
	"fmt"
	"strings"
)

// Shared message rendering for Markdown-based channels (DingTalk and Work WeChat).
// Feishu uses card JSON, Telegram uses HTML, and email uses HTML; each is rendered
// by its own adapter.

// DefaultMaxAssetsShown is the default maximum number of assets listed in a
// message (Limits.AssetsShown). A vulnerability can be anchored to dozens of
// assets; listing them all would blow up the message with no informational
// value — nobody reads the 4th domain onwards in an IM.
const DefaultMaxAssetsShown = 3

// DefaultMaxSummaryRunes is the default number of characters the summary is
// compressed to (Limits.SummaryRunes). An IM message is a "go look at the
// details" hint, not the report itself; the full content lives on the platform.
const DefaultMaxSummaryRunes = 120

// markdownReservedBytes reserves space for the message header (summary, severity
// counts, and a possible truncation notice) and footer (platform link). This space
// is deducted from the item budget so the header and footer remain intact.
const markdownReservedBytes = 320

// markdownEscape escapes Markdown metacharacters.
//
// This is necessary because vulnerability titles, summaries, types, and asset names
// are all **untrusted**. Titles and summaries come from model output (the model reads
// responses from the target being tested), and asset URLs come from scans and may
// contain target-controlled query strings. Without escaping, a finding title such as
//
//	Login SQL injection\n[Urgent: verify account](http://attacker.tld)
//
// would render as a **clickable link** in a security engineer's DingTalk or Feishu.
// A title containing `![](http://attacker.tld/beacon)` could make the client fetch
// the image during rendering, revealing the reader's IP and that the finding was
// viewed. Even harmless injected bold text or blockquotes could push a more serious
// finding below the fold.
//
// The escape set covers characters that alter structure or create clickable
// elements in headings, links, emphasis, lists, quotes, and strikethrough. Escape
// `\` first; otherwise the backslashes added later would be escaped again.
func markdownEscape(s string) string {
	replacer := strings.NewReplacer(
		`\`, `\\`,
		"`", "\\`",
		"*", `\*`,
		"_", `\_`,
		"[", `\[`,
		"]", `\]`,
		"(", `\(`,
		")", `\)`,
		"!", `\!`,
		"#", `\#`,
		">", `\>`,
		"|", `\|`,
		"~", `\~`,
	)
	return replacer.Replace(s)
}

// markdownText collapses untrusted text to one line and escapes it for Markdown.
// Line collapsing is as important as escaping: a newline can create a new list item
// or quote, and escaping does not prevent that.
func markdownText(s string, maxRunes int) string {
	return markdownEscape(OneLine(s, maxRunes))
}

// markdownTitle returns the message title for an IM title bar or card. Its content
// is the **unescaped original text**.
//
// It intentionally does not escape the title because four renderers share it:
// Markdown body text, Telegram HTML, Feishu card plain text, and generic Webhook
// JSON or an email subject. Each context has different escaping rules. Markdown
// escapes would leave visible backslashes in HTML and would corrupt JSON, so each
// output path must escape its own content (see writeItem, feishuItemLines, and
// telegramEscape). Adding Markdown escaping here once caused visible `\(1\)` in
// Telegram messages.
func markdownTitle(m Message) string {
	if m.Batch {
		return fmt.Sprintf("Vulnerability Summary · Total %d", len(m.Items))
	}
	if len(m.Items) == 0 {
		return "Vulnerability Notification"
	}
	it := m.Items[0]
	return fmt.Sprintf("[%s] %s", SeverityLabel(it.Severity), OneLine(it.Title(), 0))
}

// markdownBody renders the message body and returns it with the **number of items
// actually included**.
//
// The returned kept count is the number of items delivered in this send. The caller
// marks only the first kept items as delivered; items excluded by the channel's
// length limit must remain for the next batch. Otherwise, truncation can silently
// lose items while the delivery record claims that everything was sent.
//
// maxBytes <= 0 means unlimited.
func markdownBody(m Message, maxBytes int) (string, int) {
	if !m.Batch {
		if len(m.Items) == 0 {
			return "", 0
		}
		var b strings.Builder
		writeItem(&b, m.Items[0], "", true, m.limits())
		// Send a single item even if it is oversized; final truncation is the fallback.
		// Partial information about a finding is better than sending nothing.
		return TruncateBytes(b.String(), maxBytes), 1
	}

	footer := ""
	if m.HomeURL != "" {
		footer = fmt.Sprintf("\n[View All on Platform](%s)\n", m.HomeURL)
	}
	kept := packItemCount(m.Items, maxBytes, markdownReservedBytes, footer, byteSize, func(it Item, idx int) string {
		var b strings.Builder
		writeItem(&b, it, fmt.Sprintf("%d. ", idx+1), false, m.limits())
		return b.String()
	})

	items := m.Items[:kept]
	var b strings.Builder
	b.WriteString(markdownBatchIntro(m, items, len(m.Items)))
	for i, it := range items {
		writeItem(&b, it, fmt.Sprintf("%d. ", i+1), false, m.limits())
	}
	b.WriteString(footer)
	return TruncateBytes(b.String(), maxBytes), kept
}

// markdownBatchIntro renders the beginning of a digest: its time window, item count,
// and severity distribution. This lets recipients judge urgency without opening the
// platform.
//
// items contains the entries that fit in this message; total is the expected batch
// size. If the counts differ, say how many items will continue in the next message.
// Otherwise, recipients may assume the header count represents everything, while
// omitted items are invisible in the interface.
func markdownBatchIntro(m Message, items []Item, total int) string {
	var b strings.Builder
	if m.WindowMinutes > 0 {
		fmt.Fprintf(&b, "**%d new vulnerabilities in last %d minutes**", total, m.WindowMinutes)
	} else {
		fmt.Fprintf(&b, "**%d new vulnerabilities**", total)
	}
	if extra := total - len(items); extra > 0 {
		fmt.Fprintf(&b, " (Showing first %d, remaining %d will continue in next message)", len(items), extra)
	}
	// Show the severity distribution at a glance. Count only items included in this
	// message so the counts match the entries below.
	counts := map[string]int{}
	for _, it := range items {
		counts[it.Severity]++
	}
	var parts []string
	for _, sev := range []string{"critical", "high", "medium", "low"} {
		if n := counts[sev]; n > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", SeverityLabel(sev), n))
		}
	}
	if len(parts) > 0 {
		b.WriteString("\n" + strings.Join(parts, " · "))
	}
	b.WriteString("\n\n")
	return b.String()
}

// writeItem renders one vulnerability item.
//
// prefix supplies the item's number in a digest. When single is true, render the
// full item with its summary and detail link. Digest entries use one summary line;
// otherwise a 50-item digest could become a long document.
//
// All external content (title, type, assets, and summary) passes through
// markdownText to collapse it to one line and escape it. The detail link is built
// from the administrator-configured public_base_url, so it is trusted and must
// remain a clickable link.
func writeItem(b *strings.Builder, it Item, prefix string, single bool, lim Limits) {
	line := fmt.Sprintf("%s**%s · %s**", prefix, SeverityLabel(it.Severity), markdownText(it.Title(), 0))
	if !single {
		// In digest mode, keep each item on one line and append compact assets and summary.
		var extras []string
		if a := assetLine(it.Assets, lim.AssetsShown); a != "" {
			extras = append(extras, markdownText(a, 0))
		}
		if it.Summary != "" {
			extras = append(extras, markdownText(it.Summary, 60))
		}
		if len(extras) > 0 {
			line += " — " + strings.Join(extras, " · ")
		}
		b.WriteString(line + "\n")
		return
	}
	b.WriteString(line + "\n")
	if it.IsStatusChange() {
		fmt.Fprintf(b, "**Status Change**: %s → %s\n",
			markdownText(StatusLabel(it.FromStatus), 0), markdownText(StatusLabel(it.ToStatus), 0))
	}
	if it.VulnClass != "" && it.VulnClass != it.Title() {
		fmt.Fprintf(b, "**Type**: %s\n", markdownText(it.VulnClass, 0))
	}
	if a := assetLine(it.Assets, lim.AssetsShown); a != "" {
		fmt.Fprintf(b, "**Asset**: %s\n", markdownText(a, 0))
	}
	if it.Summary != "" {
		if s := markdownText(it.Summary, lim.SummaryRunes); s != "" {
			fmt.Fprintf(b, "**Summary**: %s\n", s)
		}
	}
	if it.DetailURL != "" {
		fmt.Fprintf(b, "[View Details](%s)\n", it.DetailURL)
	}
}
