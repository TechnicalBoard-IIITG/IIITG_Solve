package access

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"iiitgsolve/backend/internal/problems"
)

var sourceToken = regexp.MustCompile(`[\pL_][\pL\pN_]*|\d+|[^\s]`)

// Keep control flow and operators while making local variable names comparable.
var comparisonKeywords = strings.Fields("if else elif while for in range return def class and or not break continue try except raise with as import from int float double char bool void long short unsigned auto const struct vector string namespace using switch case do new delete public private true false None True False")

func fingerprints(source string) map[string]bool {
	tokens := sourceToken.FindAllString(source, -1)
	for i, token := range tokens {
		first, _ := utf8.DecodeRuneInString(token)
		if (unicode.IsLetter(first) || first == '_') && !slices.Contains(comparisonKeywords, token) {
			tokens[i] = "<identifier>"
		}
	}
	result := map[string]bool{}
	for i := 5; i <= len(tokens); i++ {
		result[strings.Join(tokens[i-5:i], " ")] = true
	}
	return result
}

func overlap(left, right, starter string) map[string]int {
	a, b := fingerprints(left), fingerprints(right)
	for token := range fingerprints(starter) {
		delete(a, token)
		delete(b, token)
	}
	shared := 0
	for token := range a {
		if b[token] {
			shared++
		}
	}
	return map[string]int{"shared": shared, "left": len(a), "right": len(b)}
}

func (s Service) compareCase(r *http.Request, t []byte) (any, error) {
	var in struct {
		SubmissionID string `json:"submission_id"`
	}
	if decode(r, &in) != nil || !uuidPattern.MatchString(in.SubmissionID) {
		return nil, invalid
	}
	id := chi.URLParam(r, "id")
	return s.run(r.Context(), t, "integrity.review", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		var left, right, language, digest string
		err := tx.QueryRowContext(ctx, `SELECT x.source_code,y.source_code,l.language,v.digest FROM integrity_cases c
 JOIN submissions l ON l.id=c.submission_id JOIN submissions r ON r.id=$2 AND r.event_id=l.event_id AND r.language=l.language AND r.owner_id<>l.owner_id
 JOIN problem_versions v ON v.id=coalesce(l.submitted_version,l.version_id) AND v.id=coalesce(r.submitted_version,r.version_id)
 JOIN submission_sources x ON x.id=l.id JOIN submission_sources y ON y.id=r.id
 WHERE c.id=$1 AND $3 NOT IN(l.owner_id,r.owner_id)`, id, in.SubmissionID, a.id).Scan(&left, &right, &language, &digest)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, missing
		}
		if err != nil {
			return nil, err
		}
		raw, err := s.Store.Get(ctx, digest)
		if err != nil {
			return nil, err
		}
		var p problems.Package
		if err = json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		return overlap(left, right, p.Templates[language].Starter), record(ctx, tx, a, "integrity.compare", "integrity_case", id, "", "", "evidence_review")
	})
}
