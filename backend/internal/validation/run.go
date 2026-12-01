// Package validation executes setter-supplied WASI commands with fresh memory for each input.
package validation

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
	"github.com/tetratelabs/wazero/sys"
	"iiitgsolve/backend/internal/problems"
)

type output struct {
	bytes.Buffer
	limit    int
	overflow bool
}

func (w *output) Write(p []byte) (int, error) {
	if w.Len()+len(p) > w.limit {
		w.overflow = true
		return 0, io.ErrShortWrite
	}
	return w.Buffer.Write(p)
}
func execute(ctx context.Context, r wazero.Runtime, m wazero.CompiledModule, input string, limits problems.Limits) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Duration(limits.TimeMS)*time.Millisecond)
	defer cancel()
	out := &output{limit: limits.OutputBytes}
	cfg := wazero.NewModuleConfig().WithName("").WithStdin(strings.NewReader(input)).WithStdout(out)
	instance, err := r.InstantiateModule(ctx, m, cfg)
	if instance != nil {
		defer instance.Close(ctx)
	}
	var exit *sys.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 0 {
		err = nil
	}
	if out.overflow {
		return "", io.ErrShortWrite
	}
	// Ignore the final line terminator across platforms. Other whitespace is significant.
	normalized := strings.ReplaceAll(out.String(), "\r\n", "\n")
	return strings.TrimSuffix(normalized, "\n"), err
}
func Run(ctx context.Context, p problems.Package) (problems.Report, error) {
	report := problems.Report{}
	runtime := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfig().WithMemoryLimitPages(uint32(p.Limits.MemoryMiB*16)).WithCloseOnContextDone(true))
	defer runtime.Close(ctx)
	if _, err := wasi_snapshot_preview1.Instantiate(ctx, runtime); err != nil {
		return report, err
	}
	programs := make([]wazero.CompiledModule, 0, 2)
	for _, b := range [][]byte{p.Reference, p.Oracle} {
		mod, err := runtime.CompileModule(ctx, b)
		if ctx.Err() != nil {
			return report, ctx.Err()
		}
		if err != nil || mod.ExportedFunctions()["_start"] == nil {
			report.Message = "Both programs must be valid WASI commands exporting _start."
			return report, nil
		}
		programs = append(programs, mod)
	}
	for i, c := range p.Cases {
		label := fmt.Sprintf("%s case %d", c.Kind, i+1)
		expected := strings.TrimSuffix(strings.ReplaceAll(c.Expected, "\r\n", "\n"), "\n")
		for j, program := range programs {
			value, err := execute(ctx, runtime, program, c.Input, p.Limits)
			if ctx.Err() != nil {
				return report, ctx.Err()
			}
			name := []string{"Reference", "Brute-force oracle"}[j]
			if err != nil {
				report.Message = name + " failed execution or exceeded a limit on " + label + "."
				return report, nil
			}
			if value != expected {
				report.Message = name + " disagrees with the expected output on " + label + "."
				return report, nil
			}
		}
		report.Checked++
	}
	report.Passed = true
	report.Message = fmt.Sprintf("Reference and brute-force oracle matched all %d cases.", report.Checked)
	return report, nil
}
