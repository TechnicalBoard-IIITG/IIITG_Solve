package problems

import (
	"strings"
	"testing"
)

func validPackage() Package {
	return Package{
		Title:           "Triangle Sum",
		Statement:       "Return the sum of 1..n.",
		Constraints:     "0 <= n <= 1000",
		Provenance:      "synthetic-fixture",
		Editorial:       "Use n*(n+1)/2.",
		Division:        "junior",
		Difficulty:      "easy",
		Topics:          []string{"math"},
		Interface:       "stdin",
		Limits:          Limits{TimeMS: 1000, MemoryMiB: 64, OutputBytes: 64},
		Templates:       map[string]Template{"python": {Starter: "print(0)"}, "cpp": {Starter: "int main(){}"}},
		Cases:           []Case{{Kind: "example", Input: "1", Expected: "1"}, {Kind: "hidden", Input: "3", Expected: "6"}, {Kind: "boundary", Input: "0", Expected: "0"}},
		ReferenceSource: "n=int(input()); print(n*(n+1)//2)",
		OracleSource:    "n=int(input()); print(sum(range(n+1)))",
		Reference:       []byte{1},
		Oracle:          []byte{2},
	}
}

func TestPackageCheckValid(t *testing.T) {
	if err := validPackage().Check(); err != nil {
		t.Fatalf("valid stdin package rejected: %v", err)
	}
	fn := validPackage()
	fn.Interface = "function"
	fn.Templates = map[string]Template{
		"python": {Starter: "def solve(n): pass", Wrapper: "print(solve(int(input())))"},
		"cpp":    {Starter: "int solve(int n);", Wrapper: "int main(){}"},
	}
	if err := fn.Check(); err != nil {
		t.Fatalf("valid function package rejected: %v", err)
	}
}

func TestPackageCheckRejections(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*Package)
	}{
		{"blank title", func(p *Package) { p.Title = "   " }},
		{"title too long", func(p *Package) { p.Title = strings.Repeat("t", 161) }},
		{"statement too long", func(p *Package) { p.Statement = strings.Repeat("s", 65537) }},
		{"invalid division", func(p *Package) { p.Division = "open" }},
		{"invalid difficulty", func(p *Package) { p.Difficulty = "extreme" }},
		{"no topics", func(p *Package) { p.Topics = nil }},
		{"too many topics", func(p *Package) {
			p.Topics = []string{"t1", "t2", "t3", "t4", "t5", "t6", "t7", "t8", "t9", "t10", "t11", "t12", "t13"}
		}},
		{"duplicate topic", func(p *Package) { p.Topics = []string{"math", "math"} }},
		{"invalid interface", func(p *Package) { p.Interface = "rpc" }},
		{"time limit zero", func(p *Package) { p.Limits.TimeMS = 0 }},
		{"memory limit too low", func(p *Package) { p.Limits.MemoryMiB = 4 }},
		{"output limit too high", func(p *Package) { p.Limits.OutputBytes = 65537 }},
		{"missing language template", func(p *Package) { delete(p.Templates, "cpp") }},
		{"function mode missing wrapper", func(p *Package) {
			p.Interface = "function"
			p.Templates["python"] = Template{Starter: "def f(): pass"}
		}},
		{"fewer than three cases", func(p *Package) { p.Cases = p.Cases[:2] }},
		{"missing boundary kind", func(p *Package) { p.Cases[2].Kind = "hidden" }},
		{"duplicate case input", func(p *Package) { p.Cases[1].Input = p.Cases[0].Input }},
		{"expected exceeds output limit", func(p *Package) { p.Cases[0].Expected = strings.Repeat("x", p.Limits.OutputBytes+1) }},
		{"empty reference wasm", func(p *Package) { p.Reference = nil }},
		{"identical reference and oracle wasm", func(p *Package) { p.Oracle = append([]byte(nil), p.Reference...) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := validPackage()
			tc.mutate(&p)
			if err := p.Check(); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}
