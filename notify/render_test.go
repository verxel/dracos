package notify

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTruncateBytesKeepsValidUTF8(t *testing.T) {
	// This is the most important invariant in this package. WeCom limits messages
	// by **bytes**; each Chinese character uses 3 bytes. A naive byte-level cut can
	// split a character, producing invalid UTF-8 that the platform rejects.
	// Test mixed Chinese and English inputs of varied lengths at every cut point.
	inputs := []string{
		"Unicode test text: café",
		"Mixed mixed text content",
		"aébécdéøe",
		"🔴🟠🟡🔵", // Four-byte emoji make incorrect cuts more obvious.
		strings.Repeat("ñ", 200),
	}
	for _, in := range inputs {
		for max := 1; max <= len(in)+2; max++ {
			got := TruncateBytes(in, max)
			if !utf8.ValidString(got) {
				t.Fatalf("input %q max=%d: produced invalid UTF-8 %q", in, max, got)
			}
			if len(got) > max {
				t.Fatalf("input %q max=%d: result is %d bytes, exceeding the limit", in, max, len(got))
			}
			// Content must remain unchanged when it is not truncated.
			if len(in) <= max && got != in {
				t.Fatalf("input %q max=%d: content changed despite being under the limit -> %q", in, max, got)
			}
		}
	}
}

func TestTruncateBytesZeroMeansUnlimited(t *testing.T) {
	long := strings.Repeat("x", 10000)
	if got := TruncateBytes(long, 0); got != long {
		t.Fatal("max=0 should mean unlimited")
	}
	if got := TruncateBytes(long, -5); got != long {
		t.Fatal("max<0 should mean unlimited")
	}
}

func TestTruncateBytesEllipsisBudget(t *testing.T) {
	// When max is smaller than the ellipsis itself, adding it must not exceed the limit.
	got := TruncateBytes("abcdefgh", 1)
	if len(got) > 1 {
		t.Fatalf("with max=1, result %q has length %d and exceeds the limit", got, len(got))
	}
	// A normal truncation should include an ellipsis.
	if got := TruncateBytes("abcdefgh", 5); !strings.HasSuffix(got, ellipsis) {
		t.Fatalf("expected an ellipsis suffix, got %q", got)
	}
}

func TestTruncateRunesCountsCharactersNotBytes(t *testing.T) {
	// Keep this distinction from TruncateBytes: Telegram limits by characters.
	// A byte-based limit would leave only about a third of a Chinese message.
	s := "éééééééééé"
	got := TruncateRunes(s, 5)
	if n := utf8.RuneCountInString(got); n != 5 {
		t.Fatalf("expected 5 characters, got %d (%q)", n, got)
	}
	// The same string should be much shorter when truncated by bytes.
	if utf8.RuneCountInString(TruncateBytes(s, 5)) >= 5 {
		t.Fatal("byte-based truncation should not produce the same character count as character-based truncation")
	}
}

func TestOneLineCollapsesWhitespace(t *testing.T) {
	got := OneLine("First line\n\nSecond line\twith tab   repeated spaces", 0)
	if strings.ContainsAny(got, "\n\t") {
		t.Fatalf("expected all whitespace to be collapsed, got %q", got)
	}
	if strings.Contains(got, "  ") {
		t.Fatalf("expected repeated spaces to be collapsed, got %q", got)
	}
	// The truncated result must remain readable and valid.
	got = OneLine("éééééééééé", 4)
	if n := utf8.RuneCountInString(got); n != 4 {
		t.Fatalf("expected 4 characters, got %d (%q)", n, got)
	}
}

func TestTruncateHTMLNeverCutsTagInHalf(t *testing.T) {
	// Truncating HTML directly can leave fragments like `<a href="htt`, causing
	// the platform to reject the entire message.
	s := `<b>Title</b>Body text text<a href="https://example.com/very/long/path">View details</a>`
	for max := 1; max <= utf8.RuneCountInString(s)+2; max++ {
		got := TruncateHTML(s, max)
		if n := utf8.RuneCountInString(got); max > 0 && n > max {
			t.Fatalf("max=%d: result has %d characters and exceeds the limit", max, n)
		}
		// The result must not end with an unclosed tag (`<` without a later `>`).
		if lt := strings.LastIndex(got, "<"); lt >= 0 && !strings.Contains(got[lt:], ">") {
			t.Fatalf("max=%d: trailing tag was cut off -> %q", max, got)
		}
	}
}

func TestAssetLineOmitsExcess(t *testing.T) {
	if got := assetLine(nil, 3); got != "" {
		t.Fatalf("expected no assets to return an empty string, got %q", got)
	}
	if got := assetLine([]string{"a", "b"}, 3); got != "a, b" {
		t.Fatalf("expected all assets to be listed under the limit, got %q", got)
	}
	// Over the limit the number of omitted assets must be noted, otherwise
	// readers cannot tell how many assets were left out.
	if got := assetLine([]string{"a", "b", "c", "d", "e"}, 2); got != "a, b and 3 more" {
		t.Fatalf("expected 5 assets with limit 2 to note the 3 omitted, got %q", got)
	}
	if got := assetLine([]string{"a", "b", "c", "d", "e", "f", "g", "h"}, 3); got != "a, b, c and 5 more" {
		t.Fatalf("expected 8 assets with limit 3 to note the 5 omitted, got %q", got)
	}
}

func TestSeverityAndStatusLabels(t *testing.T) {
	if AtLeast("", "low") {
		t.Fatal("an empty rank is 0 and should fail any threshold")
	}
	if !AtLeast("critical", "") {
		t.Fatal("an empty threshold should pass")
	}
	if got := StatusLabel("fixed"); got != "Fixed" {
		t.Fatalf("unexpected status label, got %q", got)
	}
	// Unknown statuses are echoed as-is; no label is invented.
	if got := StatusLabel("weird_status"); got != "weird_status" {
		t.Fatalf("expected an unknown status to be echoed as-is, got %q", got)
	}
}

// TestTruncateHTMLNeverCutsEntity covers an issue identified in review: truncation
// must avoid cutting HTML entities as well as tags.
//
// If `&amp;` is cut into `&amp`, a strict entity parser may reject the **entire**
// message. This is costly because long summary messages are common.
func TestTruncateHTMLNeverCutsEntity(t *testing.T) {
	s := "aaaa&amp;bbbb&lt;cccc&quot;dddd"
	for max := 1; max <= utf8.RuneCountInString(s)+2; max++ {
		got := TruncateHTML(s, max)
		// The result must not end with an entity fragment containing `&` but no `;`.
		if amp := strings.LastIndex(got, "&"); amp >= 0 && !strings.Contains(got[amp:], ";") {
			t.Fatalf("max=%d: trailing entity fragment remains: %q", max, got[amp:])
		}
		if strings.Contains(got, "&amp\x00") {
			t.Fatalf("max=%d: malformed entity found", max)
		}
	}
}
