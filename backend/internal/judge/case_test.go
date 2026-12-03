package judge

import (
	"iiitgsolve/backend/internal/problems"
	"testing"
)

func TestLanguagePreparation(t *testing.T) {
	p := problems.Package{Title: "t", Statement: "s", Constraints: "c", Provenance: "p", Editorial: "e",
		Division: "junior", Difficulty: "easy", Topics: []string{"test"}, Limits: problems.Limits{TimeMS: 125, MemoryMiB: 8, OutputBytes: 1024},
		ReferenceSource: "r", OracleSource: "o", Reference: []byte{1}, Oracle: []byte{2},
		Templates: map[string]problems.Template{"cpp": {Starter: "s", Wrapper: "cpp wrapper"}, "python": {Starter: "s", Wrapper: "python wrapper"}},
		Cases:     []problems.Case{{Kind: "example", Input: "1"}, {Kind: "boundary", Input: "2"}, {Kind: "hidden", Input: "3"}}}
	for _, mode := range []string{"function", "stdin"} {
		p.Interface = mode
		for lang, id := range map[string]int{"python": 71, "cpp": 54} {
			req, err := prepare(&p, 2, lang, "student")
			if err != nil {
				t.Fatal(err)
			}
			want := "student"
			if mode == "function" {
				want += "\n" + lang + " wrapper\n"
			}
			if string(req.Source) != want || req.LanguageID != id || string(req.Input) != "3" || req.CPU != 0.125 || req.Network || req.File != 2 {
				t.Fatalf("invalid %s %s preparation", mode, lang)
			}
		}
	}
}
