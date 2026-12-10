package access

import "testing"

func TestStarterExcluded(t *testing.T) {
	const starter = "def solve ( values ) :"
	if got := overlap(starter, starter, starter); got["shared"] != 0 {
		t.Fatal(got)
	}
	const extended = starter + " return sum ( values )"
	if got := overlap(extended, extended, starter); got["shared"] == 0 || got["shared"] != got["left"] {
		t.Fatal(got)
	}
}
