package access

import (
	"strings"
	"testing"
)

func TestValidReason(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want bool
	}{
		{name: "empty", in: "", want: false},
		{name: "whitespace only", in: "   \t\n ", want: false},
		{name: "short reason", in: "deadline extended", want: true},
		{name: "exact 500 ASCII runes", in: strings.Repeat("a", 500), want: true},
		{name: "501 ASCII runes", in: strings.Repeat("a", 501), want: false},
		{name: "exact 500 multibyte runes", in: strings.Repeat("é", 500), want: true},
		{name: "501 multibyte runes", in: strings.Repeat("é", 501), want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := validReason(tc.in); got != tc.want {
				t.Fatalf("validReason(%q) = %v, want %v", tc.name, got, tc.want)
			}
		})
	}
}
