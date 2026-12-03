package notify

import (
	"strings"
	"unicode/utf8"
)

const ellipsis = "…"

// TruncateBytes truncates string s to a maximum of max bytes, ensuring the result is valid UTF-8 and that no characters are split.
//
// Why must we truncate at character boundaries? The Markdown format used by WeCom (Work WeChat) group bots has a hard limit of 4096 **bytes** (not characters), and a single Chinese character occupies 3 bytes. Truncating by raw byte count could split a Chinese character in half, resulting in invalid UTF-8—which would cause the platform to either reject the entire message or display garbled characters (replacement characters). The approach here is to backtrack from the target cutoff position to the start of the nearest rune (identified using utf8.RuneStart, which detects continuation bytes of the form 0b10xxxxxx).
//
// If max <= 0, no limit is applied. An ellipsis is appended after truncation, unless the max value is too small to accommodate the ellipsis itself.
func TruncateBytes(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	budget := max - len(ellipsis)
	suffix := ellipsis
	if budget < 0 {
		// `max` is even shorter than the ellipsis: forgo the ellipsis and use simple truncation to ensure the result doesn't end up exceeding `max`.
		budget = max
		suffix = ""
	}
	cut := budget
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + suffix
}

// OneLine condenses multi-line text into a single line: it collapses all whitespace and then truncates the text to a specified character count.
// Useful for header lines in IM messages—summaries often contain line breaks, which can break the layout if inserted directly into tables or headers.
// A value of max <= 0 indicates no length limit.
func OneLine(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	return TruncateRunes(s, max)
}

// TruncateRunes truncates the string `s` so that it contains no more than `max` characters (as opposed to bytes),
// appending an ellipsis if the string exceeds this limit.
// If `max <= 0`, no limit is applied.
//
// The distinction between this and `TruncateBytes` lies in the requirements of the specific platform:
// WeChat Work imposes limits based on bytes, while Telegram imposes them based on the number of characters.
// Using the wrong method will not trigger an error, but it will result in the message being truncated
// much more severely than intended (e.g., since one Chinese character equals 3 bytes,
// a 4096-byte limit would leave only about 1365 characters). Therefore, both functions must be
// maintained, and the appropriate one should be selected based on the target platform.
func TruncateRunes(s string, max int) string {
	if max <= 0 {
		return s
	}
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	if max <= 1 {
		return string(runes[:max])
	}
	return string(runes[:max-1]) + ellipsis
}

// TruncateHTML truncates an HTML fragment by character count while ensuring that no tags are left incomplete.
//
// Simply truncating HTML by character count can result in broken tags—such as `<a href="htt`—which may cause a platform's parser to either reject the entire string or incorrectly treat the subsequent content as an attribute value. The approach here is to first truncate by character count, then check the end for any unclosed `<` characters; if one is found, the truncation point is moved back to just before that character.
//
// This implementation does not perform tag balancing (i.e., automatically closing tags like `</b>`). Telegram’s HTML parser handles unclosed tags automatically, and implementing manual balancing—which would require accounting for quotes within attributes, comments, and self-closing tags—would be overly complex relative to the benefit gained.
func TruncateHTML(s string, max int) string {
	if max <= 0 || len([]rune(s)) <= max {
		return s
	}
	cut := TruncateRunes(s, max)
	// If the tail is a fragment starting with `<` (i.e., there is no `>` following the final `<`), backtrack to the position before that `<`.
	if lt := strings.LastIndex(cut, "<"); lt >= 0 && !strings.Contains(cut[lt:], ">") {
		cut = cut[:lt]
	}
	// If an HTML entity at the end is truncated (e.g., `&amp;` cut off as `&amp`), we must backtrack.
	// In a parser that strictly validates entities, such a fragment could cause the **entire message** to be rejected—
	// and since aggregated messages exceeding length limits are common, it’s not worth discarding the whole notification over this.
	if amp := strings.LastIndex(cut, "&"); amp >= 0 && !strings.Contains(cut[amp:], ";") {
		cut = cut[:amp]
	}
	return cut
}

// packItemCount calculates how many items can fit **in their entirety** within a given budget,
// ensuring that the aggregated message consists only of complete items.
//
// Why include only complete items rather than rendering the entire content and then truncating it?
// Truncation would cause the latter part of the items to simply vanish, yet their delivery
// records would still be marked as "delivered"—leaving no trace in either the message itself
// or the delivery history. This effectively hides potential vulnerabilities. By packing only
// complete items, those that do not fit remain in the queue for the next batch. The `kept`
// value returned to the caller represents the actual number of items included in the message.
//
// Parameters: `maxSize <= 0` indicates no limit; `reserve` accounts for space set aside for
// message headers/footers; `size` handles length measurement (criteria vary by platform—e.g.,
// bytes for WeCom/DingTalk, character count for Telegram; using the wrong metric won't trigger
// an error, but it may result in Chinese-language messages being significantly shorter than
// the actual limit); `render` converts the item at index `idx` into its final text form—
// since length depends on the specific content, it cannot be reliably estimated.
//
// The function returns at least 1 (provided there are items remaining). In cases where a
// single item is exceptionally long, it must still be included; the caller is then responsible
// for a final truncation as a fallback. Otherwise, a single oversized item could cause the
// entire batch to become permanently stuck.
func packItemCount(items []Item, maxSize, reserve int, footer string, size func(string) int, render func(Item, int) string) int {
	if maxSize <= 0 {
		return len(items)
	}
	budget := maxSize - reserve - size(footer)
	if budget < 0 {
		budget = 0
	}
	used := 0
	for i, it := range items {
		used += size(render(it, i))
		if used > budget && i > 0 {
			return i
		}
	}
	return len(items)
}

// `byteSize` and `runeSize` represent two different ways to measure `packItemCount`.
// Explicitly naming them avoids the use of "naked" `func(s string) int` closures,
// which would otherwise make it difficult to tell at a glance which measurement method is being applied.
func byteSize(s string) int { return len(s) }
func runeSize(s string) int { return utf8.RuneCountInString(s) }

// assetLine renders a list of assets as a single line of text; if the number of assets exceeds the specified limit, the remainder are omitted and the count of omitted items is indicated.
// A single vulnerability might be linked to dozens of assets; listing them all would overwhelm the message.
func assetLine(assets []string, limit int) string {
	if len(assets) == 0 {
		return ""
	}
	if limit <= 0 || len(assets) <= limit {
		return strings.Join(assets, ", ")
	}
	return strings.Join(assets[:limit], ", ") + " and " + itoa(len(assets)-limit) + " more"
}

// itoa is a short alias for strconv.Itoa, used solely for constructing display text to avoid having to import strconv everywhere.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
