package replay

import "testing"

func TestPreChangeOffsets(t *testing.T) {
	cases := []struct {
		old, want string
		edits     []Change
		valid     bool
	}{
		{"x😀e\u0301", "猫😀E\u0301", []Change{{3, 1, "E"}, {0, 1, "猫"}}, true},
		{"😀", "", []Change{{1, 1, ""}}, false},
		{"abc", "", []Change{{0, 2, ""}, {1, 1, ""}}, false},
	}
	for _, c := range cases {
		got, valid := apply(c.old, c.edits)
		if valid != c.valid || valid && got != c.want {
			t.Errorf("apply(%q) returned %q, %v", c.old, got, valid)
		}
	}
}
