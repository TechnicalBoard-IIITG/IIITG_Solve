package judge

import (
	"iiitgsolve/backend/internal/problems"
	"testing"
)

func TestVerdicts(t *testing.T) {
	for _, tc := range []struct {
		id     int
		output string
		memory int
		want   string
	}{
		{3, "a\r\n", 0, "AC"}, {3, "a ", 0, "WA"}, {3, "long output", 0, "OLE"}, {5, "", 0, "TLE"},
		{6, "", 0, "CE"}, {8, "", 0, "OLE"}, {11, "", 0, "RE"}, {7, "", 8192, "MLE"}, {13, "", 0, "IE"}, {0, "", 0, "IE"},
	} {
		r := Result{Stdout: []byte(tc.output), Memory: tc.memory}
		r.Status.ID = tc.id
		if got := verdict(r, "a", problems.Limits{MemoryMiB: 8, OutputBytes: 4}); got != tc.want {
			t.Errorf("status %d: got %s, want %s", tc.id, got, tc.want)
		}
	}
}
