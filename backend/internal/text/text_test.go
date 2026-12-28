package text

import (
	"strings"
	"testing"
)

func TestClean(t *testing.T) {
	tests := []struct {
		name   string
		in     string
		want   string
		wantOK bool
	}{
		{name: "plain", in: "maks", want: "maks", wantOK: true},
		{name: "trims spaces", in: "  maks\n", want: "maks", wantOK: true},
		{name: "keeps inner space", in: "big maks", want: "big maks", wantOK: true},
		{name: "cyrillic and emoji", in: "Макс 🦊", want: "Макс 🦊", wantOK: true},
		{name: "max runes", in: strings.Repeat("я", 10), want: strings.Repeat("я", 10), wantOK: true},
		{name: "over max runes", in: strings.Repeat("я", 11)},
		{name: "max runes after trim", in: " " + strings.Repeat("a", 10) + " ", want: strings.Repeat("a", 10), wantOK: true},
		{name: "empty", in: ""},
		{name: "only spaces", in: " \t "},
		{name: "tab inside", in: "ma\tks"},
		{name: "newline inside", in: "ma\nks"},
		{name: "line separator inside", in: "ma\u2028s"},
		{name: "paragraph separator inside", in: "ma\u2029s"},
		{name: "line separator at the end is trimmed", in: "maks\u2028", want: "maks", wantOK: true},
		{name: "zero width space", in: "ma\u200bs"},
		{name: "right-to-left override", in: "\u202eskam"},
		{name: "invalid utf-8", in: "ma\xffs"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := Clean(tt.in, 10)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("Clean(%q) = %q, %v, want %q, %v", tt.in, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}
