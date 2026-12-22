package access

import "testing"

func TestStarterExcluded(t *testing.T) {
	const starter = "def solve ( values ) :"
	if got := overlap(starter, starter, starter); got["shared"] != 0 {
		t.Fatal(got)
	}
	const extended = starter + " return sum ( values )"
	if got := overlap(extended, extended, starter); got["shared"] == 0 || got["shared"] != got["left"] {
		t.Fatal(got)
	}
}

func TestRenamedLoop(t *testing.T) {
	a := "for index in values: total += index * index"
	b := "for item in inputs: answer += item * item"
	got := overlap(a, b, "")
	if got["shared"] == 0 || got["shared"] != got["left"] || got["shared"] != got["right"] {
		t.Fatal(got)
	}
}

func TestSimilarityBoundaries(t *testing.T) {
	t.Run("fewer than 5 tokens yields empty fingerprints", func(t *testing.T) {
		if got := fingerprints("a + b"); len(got) != 0 {
			t.Fatalf("expected empty fingerprints, got %v", got)
		}
	})

	t.Run("unicode identifiers normalize identically", func(t *testing.T) {
		a := "for α in β: γ += α"
		b := "for x in y: z += x"
		got := overlap(a, b, "")
		if got["shared"] == 0 || got["shared"] != got["left"] || got["shared"] != got["right"] {
			t.Fatalf("expected identical normalized overlap, got %v", got)
		}
	})

	t.Run("keywords are distinguished from identifiers", func(t *testing.T) {
		fpFor := fingerprints("for x in items :")
		fpIf := fingerprints("if x in items :")
		fpIdent := fingerprints("foo x in items :")
		if len(fpFor) == 0 || len(fpIf) == 0 || len(fpIdent) == 0 {
			t.Fatalf("expected non-empty fingerprints: for=%v if=%v ident=%v", fpFor, fpIf, fpIdent)
		}
		if got := overlap("for x in items :", "if x in items :", ""); got["shared"] != 0 {
			t.Fatalf("expected different keywords to have no shared fingerprint, got %v", got)
		}
		if got := overlap("return x + y ;", "alpha x + y ;", ""); got["shared"] != 0 {
			t.Fatalf("expected keyword and identifier to have no shared fingerprint, got %v", got)
		}
	})

	t.Run("disjoint snippets yield zero shared with non-zero sides", func(t *testing.T) {
		a := "for i in range ( 10 ) : pass"
		b := "while True : break ; continue ; return"
		got := overlap(a, b, "")
		if got["shared"] != 0 || got["left"] == 0 || got["right"] == 0 {
			t.Fatalf("expected shared=0 and non-zero left/right, got %v", got)
		}
	})
}
