package validation

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"strings"
	"testing"

	"iiitgsolve/backend/internal/problems"
)

func leb(n int) []byte {
	var b []byte
	for v := uint32(n); ; {
		c := byte(v & 0x7f)
		v >>= 7
		if v != 0 {
			c |= 0x80
		}
		b = append(b, c)
		if v == 0 {
			return b
		}
	}
}

func wasmSection(id byte, payload []byte) []byte {
	out := []byte{id}
	out = append(out, leb(len(payload))...)
	return append(out, payload...)
}

func wasmName(s string) []byte {
	return append(leb(len(s)), s...)
}

func wasiPrintModule(out string) []byte {
	wasm := []byte{0x00, 0x61, 0x73, 0x6d, 0x01, 0x00, 0x00, 0x00}

	// Type section: (i32,i32,i32,i32)->i32 and ()->().
	types := []byte{
		0x02,
		0x60, 0x04, 0x7f, 0x7f, 0x7f, 0x7f, 0x01, 0x7f,
		0x60, 0x00, 0x00,
	}
	wasm = append(wasm, wasmSection(1, types)...)

	// Import section: wasi_snapshot_preview1.fd_write (type 0).
	imp := []byte{0x01}
	imp = append(imp, wasmName("wasi_snapshot_preview1")...)
	imp = append(imp, wasmName("fd_write")...)
	imp = append(imp, 0x00, 0x00)
	wasm = append(wasm, wasmSection(2, imp)...)

	// Function section: _start (func index 1, type 1).
	wasm = append(wasm, wasmSection(3, []byte{0x01, 0x01})...)

	// Memory section: 1 page minimum.
	wasm = append(wasm, wasmSection(5, []byte{0x01, 0x00, 0x01})...)

	// Export section: memory (mem 0) and _start (func 1).
	exp := []byte{0x02}
	exp = append(exp, wasmName("memory")...)
	exp = append(exp, 0x02, 0x00)
	exp = append(exp, wasmName("_start")...)
	exp = append(exp, 0x00, 0x01)
	wasm = append(wasm, wasmSection(7, exp)...)

	// Code section: fd_write(1, 0, 1, 8); drop.
	body := []byte{
		0x00,       // local count
		0x41, 0x01, // i32.const 1 (stdout)
		0x41, 0x00, // i32.const 0 (iovs ptr)
		0x41, 0x01, // i32.const 1 (iovs len)
		0x41, 0x08, // i32.const 8 (nwritten ptr)
		0x10, 0x00, // call fd_write
		0x1a, // drop
		0x0b, // end
	}
	code := []byte{0x01}
	code = append(code, leb(len(body))...)
	code = append(code, body...)
	wasm = append(wasm, wasmSection(10, code)...)

	// Data section: iovec {ptr=16, len=len(out)} at offset 0, nwritten at 8, out at 16.
	mem := make([]byte, 16+len(out))
	binary.LittleEndian.PutUint32(mem[0:4], 16)
	binary.LittleEndian.PutUint32(mem[4:8], uint32(len(out)))
	copy(mem[16:], out)
	data := []byte{0x01, 0x00, 0x41, 0x00, 0x0b}
	data = append(data, leb(len(mem))...)
	data = append(data, mem...)
	wasm = append(wasm, wasmSection(11, data)...)

	return wasm
}

func defaultLimits() problems.Limits {
	return problems.Limits{TimeMS: 1000, MemoryMiB: 16, OutputBytes: 64}
}

func TestOutputWriteBoundary(t *testing.T) {
	w := &output{limit: 5}
	n, err := w.Write([]byte("abc"))
	if err != nil || n != 3 || w.overflow {
		t.Fatalf("first write: n=%d err=%v overflow=%v", n, err, w.overflow)
	}
	n, err = w.Write([]byte("de"))
	if err != nil || n != 2 || w.overflow {
		t.Fatalf("exact limit write: n=%d err=%v overflow=%v", n, err, w.overflow)
	}
	if w.String() != "abcde" {
		t.Fatalf("got %q, want %q", w.String(), "abcde")
	}
	n, err = w.Write([]byte("f"))
	if !errors.Is(err, io.ErrShortWrite) || n != 0 || !w.overflow {
		t.Fatalf("overflow write: n=%d err=%v overflow=%v", n, err, w.overflow)
	}
	if w.String() != "abcde" {
		t.Fatalf("overflow modified buffer: got %q, want %q", w.String(), "abcde")
	}
}

func TestRunInvalidModules(t *testing.T) {
	valid := wasiPrintModule("ok\n")
	noStart := []byte{0x00, 0x61, 0x73, 0x6d, 0x01, 0x00, 0x00, 0x00}
	bad := []byte("not wasm")

	cases := []struct {
		name string
		ref  []byte
		ora  []byte
	}{
		{name: "invalid reference", ref: bad, ora: valid},
		{name: "invalid oracle", ref: valid, ora: bad},
		{name: "missing _start export", ref: noStart, ora: valid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			report, err := Run(context.Background(), problems.Package{
				Limits:    defaultLimits(),
				Reference: tc.ref,
				Oracle:    tc.ora,
			})
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if report.Passed || report.Checked != 0 {
				t.Fatalf("got Passed=%v Checked=%d, want false/0", report.Passed, report.Checked)
			}
			if !strings.Contains(report.Message, "valid WASI commands exporting _start") {
				t.Fatalf("unexpected message: %q", report.Message)
			}
		})
	}
}

func TestRunWASIModules(t *testing.T) {
	helloCRLF := wasiPrintModule("hello\r\n")
	helloExtraNL := wasiPrintModule("hello\n\n")
	wrong := wasiPrintModule("wrong\n")
	tooLong := wasiPrintModule(strings.Repeat("a", 65))

	t.Run("matching CRLF and single trailing newline", func(t *testing.T) {
		report, err := Run(context.Background(), problems.Package{
			Limits:    defaultLimits(),
			Reference: helloCRLF,
			Oracle:    helloCRLF,
			Cases:     []problems.Case{{Kind: "example", Input: "", Expected: "hello\n"}},
		})
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if !report.Passed || report.Checked != 1 {
			t.Fatalf("got Passed=%v Checked=%d Msg=%q", report.Passed, report.Checked, report.Message)
		}
	})

	t.Run("trailing extra newline disagrees", func(t *testing.T) {
		report, err := Run(context.Background(), problems.Package{
			Limits:    defaultLimits(),
			Reference: helloExtraNL,
			Oracle:    helloExtraNL,
			Cases:     []problems.Case{{Kind: "example", Input: "", Expected: "hello"}},
		})
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if report.Passed || !strings.Contains(report.Message, "disagrees") {
			t.Fatalf("got Passed=%v Msg=%q", report.Passed, report.Message)
		}
	})

	t.Run("oracle disagrees", func(t *testing.T) {
		report, err := Run(context.Background(), problems.Package{
			Limits:    defaultLimits(),
			Reference: helloCRLF,
			Oracle:    wrong,
			Cases:     []problems.Case{{Kind: "example", Input: "", Expected: "hello"}},
		})
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if report.Passed || !strings.Contains(report.Message, "Brute-force oracle disagrees") {
			t.Fatalf("got Passed=%v Msg=%q", report.Passed, report.Message)
		}
	})

	t.Run("output exceeds limit", func(t *testing.T) {
		report, err := Run(context.Background(), problems.Package{
			Limits:    defaultLimits(),
			Reference: tooLong,
			Oracle:    tooLong,
			Cases:     []problems.Case{{Kind: "example", Input: "", Expected: "a"}},
		})
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if report.Passed || !strings.Contains(report.Message, "exceeded a limit") {
			t.Fatalf("got Passed=%v Msg=%q", report.Passed, report.Message)
		}
	})

	t.Run("cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := Run(ctx, problems.Package{
			Limits:    defaultLimits(),
			Reference: helloCRLF,
			Oracle:    helloCRLF,
			Cases:     []problems.Case{{Kind: "example", Input: "", Expected: "hello"}},
		})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})
}
