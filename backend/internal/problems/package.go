// Package problems defines the immutable private artifact for one problem revision.
package problems

import (
	"bytes"
	"fmt"
	"strings"
)

const MaxPackage = 8 << 20

type Case struct {
	Kind     string `json:"kind"`
	Input    string `json:"input"`
	Expected string `json:"expected"`
}
type Template struct {
	Starter string `json:"starter"`
	Wrapper string `json:"wrapper"`
}
type Limits struct {
	TimeMS      int `json:"time_ms"`
	MemoryMiB   int `json:"memory_mib"`
	OutputBytes int `json:"output_bytes"`
}
type Package struct {
	Title           string              `json:"title"`
	Statement       string              `json:"statement"`
	Constraints     string              `json:"constraints"`
	Provenance      string              `json:"provenance"`
	Editorial       string              `json:"editorial"`
	Division        string              `json:"division"`
	Difficulty      string              `json:"difficulty"`
	Topics          []string            `json:"topics"`
	Interface       string              `json:"interface"`
	Limits          Limits              `json:"limits"`
	Templates       map[string]Template `json:"templates"`
	Cases           []Case              `json:"cases"`
	Reference       []byte              `json:"reference_wasm"`
	ReferenceSource string              `json:"reference_source"`
	OracleSource    string              `json:"oracle_source"`
	Oracle          []byte              `json:"oracle_wasm"`
}

func (p Package) Check() error {
	for _, s := range []string{p.Title, p.Statement, p.Constraints, p.Provenance, p.Editorial, p.ReferenceSource, p.OracleSource} {
		if strings.TrimSpace(s) == "" || len(s) > 65536 {
			return fmt.Errorf("required text is empty or too long")
		}
	}
	if len(p.Title) > 160 || (p.Division != "junior" && p.Division != "senior") {
		return fmt.Errorf("invalid title or division")
	}
	switch p.Difficulty {
	case "easy", "medium", "hard":
	default:
		return fmt.Errorf("invalid difficulty")
	}
	if len(p.Topics) < 1 || len(p.Topics) > 12 {
		return fmt.Errorf("supply one to twelve topics")
	}
	seen := map[string]bool{}
	for _, topic := range p.Topics {
		if strings.TrimSpace(topic) == "" || len(topic) > 64 || seen[topic] {
			return fmt.Errorf("invalid or duplicate topic")
		}
		seen[topic] = true
	}
	if p.Interface != "stdin" && p.Interface != "function" {
		return fmt.Errorf("invalid interface")
	}
	if p.Limits.TimeMS < 1 || p.Limits.TimeMS > 5000 || p.Limits.MemoryMiB < 8 || p.Limits.MemoryMiB > 256 || p.Limits.OutputBytes < 1 || p.Limits.OutputBytes > 65536 {
		return fmt.Errorf("invalid execution limits")
	}
	if len(p.Templates) != 2 {
		return fmt.Errorf("supply Python and C++ templates")
	}
	for _, lang := range []string{"python", "cpp"} {
		t := p.Templates[lang]
		if strings.TrimSpace(t.Starter) == "" || (p.Interface == "function" && strings.TrimSpace(t.Wrapper) == "") {
			return fmt.Errorf("incomplete language template")
		}
	}
	if len(p.Cases) < 3 || len(p.Cases) > 64 {
		return fmt.Errorf("supply three to sixty-four cases")
	}
	kinds := map[string]bool{}
	inputs := map[string]bool{}
	for _, c := range p.Cases {
		switch c.Kind {
		case "example", "hidden", "boundary":
		default:
			return fmt.Errorf("invalid case kind")
		}
		if inputs[c.Input] || len(c.Input) > 65536 || len(c.Expected) > p.Limits.OutputBytes {
			return fmt.Errorf("duplicate input or case exceeds limits")
		}
		inputs[c.Input] = true
		kinds[c.Kind] = true
	}
	if len(kinds) != 3 {
		return fmt.Errorf("include examples, hidden cases and boundary cases")
	}
	if len(p.Reference) == 0 || len(p.Oracle) == 0 || bytes.Equal(p.Reference, p.Oracle) {
		return fmt.Errorf("supply distinct reference and brute-force programs")
	}
	return nil
}
