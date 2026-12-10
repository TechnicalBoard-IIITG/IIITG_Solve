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

func TestRenamedLoop(t *testing.T) {
	a := "for index in values: total += index * index"
	b := "for item in inputs: answer += item * item"
	got := overlap(a, b, "")
	if got["shared"] == 0 || got["shared"] != got["left"] || got["shared"] != got["right"] {
		t.Fatal(got)
	}
}
