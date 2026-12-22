package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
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

	types := []byte{
		0x02,
		0x60, 0x04, 0x7f, 0x7f, 0x7f, 0x7f, 0x01, 0x7f,
		0x60, 0x00, 0x00,
	}
	wasm = append(wasm, wasmSection(1, types)...)

	imp := []byte{0x01}
	imp = append(imp, wasmName("wasi_snapshot_preview1")...)
	imp = append(imp, wasmName("fd_write")...)
	imp = append(imp, 0x00, 0x00)
	wasm = append(wasm, wasmSection(2, imp)...)

	wasm = append(wasm, wasmSection(3, []byte{0x01, 0x01})...)
	wasm = append(wasm, wasmSection(5, []byte{0x01, 0x00, 0x01})...)

	exp := []byte{0x02}
	exp = append(exp, wasmName("memory")...)
	exp = append(exp, 0x02, 0x00)
	exp = append(exp, wasmName("_start")...)
	exp = append(exp, 0x00, 0x01)
	wasm = append(wasm, wasmSection(7, exp)...)

	body := []byte{
		0x00,
		0x41, 0x01,
		0x41, 0x00,
		0x41, 0x01,
		0x41, 0x08,
		0x10, 0x00,
		0x1a,
		0x0b,
	}
	code := []byte{0x01}
	code = append(code, leb(len(body))...)
	code = append(code, body...)
	wasm = append(wasm, wasmSection(10, code)...)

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

func validPackage() problems.Package {
	return problems.Package{
		Title:           "Echo OK",
		Statement:       "Print ok.",
		Constraints:     "None.",
		Provenance:      "Unit test fixture.",
		Editorial:       "Always print ok.",
		Division:        "junior",
		Difficulty:      "easy",
		Topics:          []string{"io"},
		Interface:       "stdin",
		Limits:          problems.Limits{TimeMS: 1000, MemoryMiB: 16, OutputBytes: 64},
		Templates: map[string]problems.Template{
			"python": {Starter: "print('ok')"},
			"cpp":    {Starter: "int main() {}"},
		},
		Cases: []problems.Case{
			{Kind: "example", Input: "1", Expected: "ok\n"},
			{Kind: "hidden", Input: "2", Expected: "ok\n"},
			{Kind: "boundary", Input: "3", Expected: "ok\n"},
		},
		Reference:       wasiPrintModule("ok\n"),
		ReferenceSource: "print('ok')",
		Oracle:          wasiPrintModule("ok\r\n"),
		OracleSource:    "print('ok', end='\\r\\n')",
	}
}

func TestValidatorHandlerInvalidPackage(t *testing.T) {
	validBody, err := json.Marshal(validPackage())
	if err != nil {
		t.Fatalf("marshal valid package: %v", err)
	}

	cases := []struct {
		name string
		body []byte
	}{
		{
			name: "invalid JSON",
			body: []byte(`{not-json`),
		},
		{
			name: "trailing JSON token",
			body: append(append([]byte{}, validBody...), []byte(`{}`)...),
		},
		{
			name: "fails package check",
			body: []byte(`{}`),
		},
	}

	handler := newHandler()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/validate", bytes.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("%s: status = %d, want %d (body: %q)", tc.name, rec.Code, http.StatusBadRequest, rec.Body.String())
			}
		})
	}
}

func TestValidatorHandlerValidPackage(t *testing.T) {
	body, err := json.Marshal(validPackage())
	if err != nil {
		t.Fatalf("marshal valid package: %v", err)
	}

	handler := newHandler()
	req := httptest.NewRequest(http.MethodPost, "/validate", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d (body: %q)", rec.Code, http.StatusOK, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("Content-Type = %q, want application/json", ct)
	}
	var report problems.Report
	if err := json.NewDecoder(rec.Body).Decode(&report); err != nil {
		t.Fatalf("decode report: %v", err)
	}
	if !report.Passed || report.Checked != 3 {
		t.Fatalf("report = %+v, want Passed=true Checked=3", report)
	}
}
