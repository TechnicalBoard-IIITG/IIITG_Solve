package judge

import (
	"iiitgsolve/backend/internal/problems"
	"testing"
)

func TestVerdicts(t *testing.T) {
	for _, tc := range []struct {
		id         int
		output     string
		memory     int
		exitSignal int
		want       string
	}{
		{3, "a\r\n", 0, 0, "AC"}, {3, "a ", 0, 0, "WA"}, {3, "long output", 0, 0, "OLE"}, {5, "", 0, 0, "TLE"},
		{6, "", 0, 0, "CE"}, {8, "", 0, 0, "OLE"}, {11, "", 0, 0, "RE"}, {7, "", 8192, 0, "MLE"}, {13, "", 0, 0, "IE"}, {0, "", 0, 0, "IE"},
		{11, "", 0, 25, "OLE"},
		{4, "a", 0, 0, "WA"},
		{11, "long output", 0, 0, "OLE"},
		{7, "", 8191, 0, "RE"},
		{7, "", 8192, 0, "MLE"},
		{3, "a\n\n", 0, 0, "WA"},
	} {
		r := Result{Stdout: []byte(tc.output), Memory: tc.memory, ExitSignal: tc.exitSignal}
		r.Status.ID = tc.id
		if got := verdict(r, "a", problems.Limits{MemoryMiB: 8, OutputBytes: 4}); got != tc.want {
			t.Errorf("status %d (out=%q mem=%d sig=%d): got %s, want %s", tc.id, tc.output, tc.memory, tc.exitSignal, got, tc.want)
		}
	}
}
