//go:build linux && !android && (amd64 || arm64)

package linux

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/egoist/mygo/internal/platform"
)

func TestClampSurrounding(t *testing.T) {
	t.Run("short text unchanged", func(t *testing.T) {
		got, cur := clampSurrounding("你好世界", len("你好"))
		if got != "你好世界" || cur != len("你好") {
			t.Fatalf("got (%q, %d), want (%q, %d)", got, cur, "你好世界", len("你好"))
		}
	})

	longASCII := strings.Repeat("abcdefghij", 600) // 6000 bytes
	longCJK := strings.Repeat("你好世界测试", 300)       // 5400 bytes (3 bytes/rune)

	for _, tc := range []struct {
		name   string
		text   string
		cursor int
	}{
		{"ascii start", longASCII, 0},
		{"ascii middle", longASCII, 3000},
		{"ascii end", longASCII, len(longASCII)},
		{"cjk start", longCJK, 0},
		{"cjk middle", longCJK, 2700},
		{"cjk end", longCJK, len(longCJK)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, cur := clampSurrounding(tc.text, tc.cursor)
			if len(got) > maxSurroundingBytes {
				t.Fatalf("len(got) = %d, want <= %d", len(got), maxSurroundingBytes)
			}
			if !utf8.ValidString(got) {
				t.Fatalf("sliced surrounding text is not valid UTF-8")
			}
			if cur < 0 || cur > len(got) {
				t.Fatalf("cursor %d out of range [0, %d]", cur, len(got))
			}
			if cur < len(got) && !utf8.RuneStart(got[cur]) {
				t.Fatalf("cursor %d is not on a UTF-8 rune boundary", cur)
			}
			// Verify the rune at cursor matches the original text.
			origR, _ := utf8.DecodeRuneInString(tc.text[tc.cursor:])
			gotR, _ := utf8.DecodeRuneInString(got[cur:])
			if origR != gotR {
				t.Fatalf("rune at cursor = %q, want %q", gotR, origR)
			}
		})
	}

	t.Run("surface surrounding caps long text", func(t *testing.T) {
		s := &surface{input: platform.TextInputState{Active: true, Text: longCJK, End: utf8.RuneCountInString(longCJK) / 2}}
		got, cur := s.surrounding()
		if len(got) > maxSurroundingBytes || !utf8.ValidString(got) || cur < 0 || cur > len(got) {
			t.Fatalf("invalid surrounding result: len=%d valid=%v cur=%d", len(got), utf8.ValidString(got), cur)
		}
	})
}
