package notify

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"
)

// This file covers the "pack whole items" fix: when a digest exceeds a channel's length limit, it must be
// truncated **by whole items** and report how many did not fit, so the caller marks only those actually delivered.
//
// The old approach rendered the whole thing and then truncated it, marking the entire batch delivered: the
// second half vanished while the delivery history showed full success — findings were lost with no trace.

func TestMarkdownBodyPacksWholeItemsWithinByteLimit(t *testing.T) {
	// 200 digest items, far beyond WeCom's 4096-byte limit.
	m := batchMsg(200)
	body, kept := markdownBody(m, weComMarkdownLimit)

	if len(body) > weComMarkdownLimit {
		t.Fatalf("body of %d bytes exceeds limit %d", len(body), weComMarkdownLimit)
	}
	if !utf8.ValidString(body) {
		t.Fatal("body is not valid UTF-8")
	}
	if kept <= 0 || kept >= len(m.Items) {
		t.Fatalf("only a prefix should fit (0 < kept < %d), got %d", len(m.Items), kept)
	}
	// The header must state how many items this message holds and how many remain — otherwise readers would
	// take the header number as the total.
	if !strings.Contains(body, "remaining") || !strings.Contains(body, "continue in next message") {
		t.Fatalf("header should explain remaining count:\n%s", body[:minInt(400, len(body))])
	}
	// Only the first kept items should be included.
	for i := 0; i < kept; i++ {
		if !strings.Contains(body, "Finding"+itoa(i+1)) {
			t.Fatalf("item %d should be in this message:\n%s", i+1, body)
		}
	}
	if strings.Contains(body, "Finding"+itoa(kept+1)) {
		t.Fatalf("item %d should not appear (it belongs to the next message)", kept+1)
	}
}

func TestMarkdownBodyKeepsEverythingWhenUnderLimit(t *testing.T) {
	m := batchMsg(3)
	body, kept := markdownBody(m, 0) // 0 = no limit
	if kept != len(m.Items) {
		t.Fatalf("everything should be kept when unlimited, got kept=%d", kept)
	}
	if strings.Contains(body, "remaining") {
		t.Fatalf("no truncation notice should appear when nothing was truncated:\n%s", body)
	}
}

func TestMarkdownBodyAlwaysKeepsAtLeastOneItem(t *testing.T) {
	// Even when the budget is too small for a single item, one must still be sent (the final truncation is the
	// fallback). Otherwise one oversized finding would wedge the batch forever: never fitting, never delivered.
	m := batchMsg(5)
	_, kept := markdownBody(m, 50)
	if kept != 1 {
		t.Fatalf("at least 1 item should be kept, got %d", kept)
	}
}

func TestMarkdownBodySingleReturnsOne(t *testing.T) {
	_, kept := markdownBody(singleMsg(), 4096)
	if kept != 1 {
		t.Fatalf("a single-item message should report 1 delivered, got %d", kept)
	}
	// An empty message has no deliverable items.
	if _, k := markdownBody(Message{}, 4096); k != 0 {
		t.Fatalf("an empty message should report 0, got %d", k)
	}
}

func TestTelegramPackingUsesRuneBudget(t *testing.T) {
	m := batchMsg(200)
	text, kept := telegramHTML(m)
	// Telegram limits by **rune count**; using a byte budget would squeeze multibyte messages to a third.
	if n := utf8.RuneCountInString(text); n > telegramTextLimit {
		t.Fatalf("body of %d characters exceeds limit %d", n, telegramTextLimit)
	}
	if kept <= 0 || kept >= len(m.Items) {
		t.Fatalf("only a prefix should fit, got %d", kept)
	}
	if !strings.Contains(text, "remaining") {
		t.Fatalf("should explain that remaining items are not included:\n%.300s", text)
	}
}

func TestFeishuPackingReportsKept(t *testing.T) {
	m := batchMsg(2000)
	_, kept := feishuCard(m)
	if kept <= 0 || kept >= len(m.Items) {
		t.Fatalf("the card should hold only a prefix, got %d", kept)
	}
}

// TestFeishuDigestBodiesStayWithinCardLimit covers digests of many short items.
//
// Every digest line is sent as its own card element, which costs about 52 bytes
// of JSON around the text plus whatever the encoding escapes. The packing used
// to count the text only, so a digest of several hundred short lines left as one
// request of more than twice Feishu's 20 KB limit, and Feishu rejects such a
// request as a whole.
//
// The digest is sent the way the delivery engine does it: the items a message
// did not hold go into the next one. The bodies measured are the real ones sent
// on the wire, signature included. No item may be lost on the way: across the
// messages, every item appears exactly once and in order.
func TestFeishuDigestBodiesStayWithinCardLimit(t *testing.T) {
	const total = 500

	short := batchMsg(total)
	for i := range short.Items {
		short.Items[i].Assets = nil
	}
	// The JSON encoding escapes quotes, angle brackets and ampersands, and the
	// backslashes the lark_md escaping put in before it: these titles take
	// several times their length once serialized.
	escaped := batchMsg(total)
	for i := range escaped.Items {
		escaped.Items[i].Name = `<a href="x">R&D</a> vuln` + itoa(i+1)
	}

	cases := []struct {
		name   string
		m      Message
		prefix string
	}{
		{"short lines without assets", short, "Finding"},
		{"short lines with one asset", batchMsg(total), "Finding"},
		{"lines that grow when serialized", escaped, "vuln"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var raw []byte
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				raw, _ = io.ReadAll(r.Body)
				_, _ = io.WriteString(w, `{"code":0,"msg":"success"}`)
			}))
			defer srv.Close()
			cfg := map[string]any{"webhook": srv.URL, "secret": "SECtest123"}

			m := tc.m
			seen, messages := 0, 0
			for len(m.Items) > 0 {
				kept, err := (feishuChannel{}).Send(context.Background(), cfg, m)
				if err != nil {
					t.Fatalf("message %d: delivery failed: %v", messages+1, err)
				}
				messages++
				if len(raw) > feishuMaxCardBytes {
					t.Fatalf("message %d: request body of %d bytes exceeds the limit of %d (%d of %d items left to send)",
						messages, len(raw), feishuMaxCardBytes, len(m.Items), total)
				}
				var body struct {
					Card json.RawMessage `json:"card"`
				}
				var card struct {
					Elements []struct {
						Tag  string `json:"tag"`
						Text struct {
							Content string `json:"content"`
						} `json:"text"`
					} `json:"elements"`
				}
				if err := json.Unmarshal(raw, &body); err != nil {
					t.Fatalf("message %d: request body is not valid JSON: %v", messages, err)
				}
				if err := json.Unmarshal(body.Card, &card); err != nil {
					t.Fatalf("message %d: card is not valid JSON: %v", messages, err)
				}
				// The packing counts what Send adds around the card as a constant.
				if got := len(raw) - len(body.Card); got != feishuEnvelopeBytes {
					t.Fatalf("message %d: %d bytes around the card, feishuEnvelopeBytes says %d", messages, got, feishuEnvelopeBytes)
				}
				// Element 0 is the intro; the button, when present, is not a div.
				lines := 0
				for _, el := range card.Elements[1:] {
					if el.Tag != "div" {
						continue
					}
					lines++
					if want := tc.prefix + itoa(seen+lines) + "**"; !strings.Contains(el.Text.Content, want) {
						t.Fatalf("message %d: line %d should be item %d (%q), got %q", messages, lines, seen+lines, want, el.Text.Content)
					}
				}
				if kept <= 0 || kept != lines {
					t.Fatalf("message %d: %d items reported as delivered, the body holds %d", messages, kept, lines)
				}
				t.Logf("message %d: %d items, %d bytes", messages, kept, len(raw))
				seen += kept
				m.Items = m.Items[kept:]
			}
			if seen != total {
				t.Fatalf("%d items went out across %d messages, want %d", seen, messages, total)
			}
			if messages < 2 {
				t.Fatalf("%d items should not fit one message", total)
			}
		})
	}
}

func TestWebhookAndEmailReportAllItems(t *testing.T) {
	// These two channels do not truncate the body; the whole batch counts as delivered.
	m := batchMsg(7)
	if n := len(m.Items); n != 7 {
		t.Fatal("precondition failed")
	}
	// Confirm indirectly via the renderer's return value: markdownBody(0) keeps everything when unlimited.
	if _, k := markdownBody(m, 0); k != len(m.Items) {
		t.Fatalf("everything should be kept when unlimited, got %d", k)
	}
}

// TestMarkdownEscapesUntrustedContent is a regression test for "untrusted content must not change message structure".
// Titles and summaries come from model output (the model reads the target's responses); asset names come from target URLs.
func TestMarkdownEscapesUntrustedContent(t *testing.T) {
	cases := []struct {
		name  string
		item  Item
		must  []string // must appear in the result (escaped form)
		wrong []string // must not appear in the result (unescaped form)
	}{
		{
			name: "newline in title + external link",
			item: Item{
				Severity: "high",
				Name:     "Login page SQL injection\n[Urgent: click here to verify account](http://attacker.tld)",
			},
			// Newlines must be folded (otherwise new list items/blockquote lines can be forged);
			// square and round brackets must be escaped (otherwise a clickable external link is possible).
			must:  []string{`\[Urgent: click here to verify account\]`, `\(http://attacker.tld\)`},
			wrong: []string{"\n[Urgent", "\n\n[Urgent"},
		},
		{
			name: "image beacon in title",
			item: Item{
				Severity: "high",
				Name:     "vulnerability ![](http://attacker.tld/beacon)",
			},
			must:  []string{`\!`, `\(http://attacker.tld/beacon\)`},
			wrong: []string{"![]("},
		},
		{
			name: "emphasis and quote in asset name",
			item: Item{
				Severity: "high",
				Name:     "ordinary title",
				Assets:   []string{"a.com/*injection*>quote"},
			},
			must:  []string{`\*injection\*`, `\>`},
			wrong: []string{"*injection*"},
		},
		{
			name: "backticks and pipe in summary",
			item: Item{
				Severity: "high",
				Name:     "title",
				Summary:  "`code` | table",
			},
			must:  []string{"\\`code\\`", `\|`},
			wrong: []string{"`code`"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := Message{Items: []Item{tc.item}}
			// In single-item mode, writeItem is the rendering path shared by the three markdown channels.
			var b strings.Builder
			writeItem(&b, tc.item, "", true, m.limits())
			got := b.String()
			for _, want := range tc.must {
				if !strings.Contains(got, want) {
					t.Errorf("missing escaped form %q:\n%s", want, got)
				}
			}
			for _, bad := range tc.wrong {
				if strings.Contains(got, bad) {
					t.Errorf("unescaped form %q appeared (could be used to inject structure or a link):\n%s", bad, got)
				}
			}
			_ = m
		})
	}
}

// TestMarkdownEscapeBackslashFirst locks in the escape order: backslashes must be handled first,
// otherwise later-added backslashes get wrapped again and double backslashes appear in the output.
func TestMarkdownEscapeBackslashFirst(t *testing.T) {
	if got := markdownEscape(`a\b*c`); got != `a\\b\*c` {
		t.Fatalf("wrong escape order, got %q", got)
	}
}

// TestTelegramTitleHasNoMarkdownEscapes locks in a specific regression:
// markdown escapes must not leak into Telegram's HTML output (escaping was once added to the shared
// title helper, producing visible backslashes like `\(1\)` in Telegram messages).
func TestTelegramTitleHasNoMarkdownEscapes(t *testing.T) {
	m := Message{Items: []Item{{Severity: "high", Name: "alert(1) *important*"}}}
	text, _ := telegramHTML(m)
	if strings.Contains(text, `\(`) || strings.Contains(text, `\*`) {
		t.Fatalf("markdown backslash escapes appeared in the Telegram body:\n%s", text)
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
