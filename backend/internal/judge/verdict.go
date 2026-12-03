package judge

import (
	"iiitgsolve/backend/internal/problems"
	"strings"
)

func normalized(s string) string {
	return strings.TrimSuffix(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
}

// Only these short verdicts leave the worker. Diagnostics may contain hidden inputs.
func verdict(r Result, expected string, limits problems.Limits) string {
	switch r.Status.ID {
	case 3, 4:
		if len(r.Stdout) > limits.OutputBytes {
			return "OLE"
		}
		if r.Status.ID == 4 || normalized(string(r.Stdout)) != normalized(expected) {
			return "WA"
		}
		return "AC"
	case 5:
		return "TLE"
	case 6:
		return "CE"
	case 8:
		return "OLE" // SIGXFSZ
	case 7, 9, 10, 11, 12, 14:
		if r.ExitSignal == 25 || len(r.Stdout) > limits.OutputBytes {
			return "OLE"
		}
		if r.Memory >= limits.MemoryMiB*1024 {
			return "MLE"
		}
		return "RE"
	default:
		return "IE"
	}
}
