package replay

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"regexp"
	"sort"
	"unicode/utf16"
)

type Change struct {
	Offset int    `json:"offset"`
	Delete int    `json:"delete_length"`
	Text   string `json:"text"`
}
type Event struct {
	Seq     int64    `json:"seq"`
	Elapsed int64    `json:"elapsed_ms"`
	Kind    string   `json:"kind"`
	Model   string   `json:"model,omitempty"`
	Source  *string  `json:"source,omitempty"`
	Changes []Change `json:"changes,omitempty"`
	Cause   string   `json:"cause,omitempty"`
	Length  *int     `json:"length,omitempty"`
	Attempt string   `json:"attempt,omitempty"`
}
type Batch struct {
	First  int64   `json:"first_seq"`
	Events []Event `json:"events"`
}
type Marker struct {
	Attempt, Model string
	Seq            int64
	Digest         []byte
}

var uuid = regexp.MustCompile("^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}$")
var Invalid = errors.New("invalid replay batch")

func (b Batch) Validate() error {
	if b.First < 1 || b.First > 1<<52 || len(b.Events) == 0 || len(b.Events) > 64 {
		return Invalid
	}
	for i, e := range b.Events {
		if e.Seq != b.First+int64(i) || e.Elapsed < 0 {
			return Invalid
		}
		modeled := false
		switch e.Kind {
		case "snapshot", "edit", "submit", "paste", "language", "run":
			modeled = true
		case "focus", "blur", "visible", "hidden", "online", "offline", "gap":
		default:
			return Invalid
		}
		if (modeled && e.Model != "python" && e.Model != "cpp") || (!modeled && e.Model != "") {
			return Invalid
		}
		if (e.Source != nil) != (e.Kind == "snapshot") || (e.Length != nil) != (e.Kind == "paste") || (len(e.Changes) > 0) != (e.Kind == "edit") ||
			(e.Attempt != "") != (e.Kind == "submit") {
			return Invalid
		}
		if e.Attempt != "" && !uuid.MatchString(e.Attempt) || e.Length != nil && *e.Length < 0 || len(e.Changes) > 4096 {
			return Invalid
		}
		if e.Cause != "" && (e.Kind != "edit" || e.Cause != "undo" && e.Cause != "redo") {
			return Invalid
		}
		for _, c := range e.Changes {
			if c.Offset < 0 || c.Delete < 0 {
				return Invalid
			}
		}
	}
	return nil
}

func apply(source string, changes []Change) (string, bool) {
	units := utf16.Encode([]rune(source))
	edits := append([]Change(nil), changes...)
	sort.SliceStable(edits, func(i, j int) bool { return edits[i].Offset < edits[j].Offset })
	boundary := func(i int) bool { return i == 0 || i == len(units) || units[i] < 0xdc00 || units[i] > 0xdfff }
	var result []uint16
	end := 0
	for _, c := range edits {
		if c.Offset < end || c.Offset > len(units) || c.Delete > len(units)-c.Offset || !boundary(c.Offset) || !boundary(c.Offset+c.Delete) {
			return "", false
		}
		result = append(result, units[end:c.Offset]...)
		result = append(result, utf16.Encode([]rune(c.Text))...)
		end = c.Offset + c.Delete
	}
	result = append(result, units[end:]...)
	if len(result) > 256*1024 {
		return "", false
	}
	return string(utf16.Decode(result)), true
}

func (b Batch) Reconstruct(models map[string]string, gap bool) ([]Marker, bool) {
	if gap {
		clear(models)
	}
	var markers []Marker
	for _, e := range b.Events {
		marker, incomplete := e.reconstruct(models)
		gap = gap || incomplete
		if marker != nil {
			markers = append(markers, *marker)
		}
	}
	return markers, gap
}

func (e Event) reconstruct(models map[string]string) (*Marker, bool) {
	switch e.Kind {
	case "gap":
		clear(models)
		return nil, true
	case "snapshot":
		models[e.Model] = *e.Source
	case "edit":
		src, known := models[e.Model]
		if known {
			src, known = apply(src, e.Changes)
		}
		if !known {
			delete(models, e.Model)
			return nil, true
		}
		models[e.Model] = src
	case "submit":
		marker := &Marker{Attempt: e.Attempt, Model: e.Model, Seq: e.Seq}
		if src, ok := models[e.Model]; ok {
			sum := sha256.Sum256([]byte(src))
			marker.Digest = sum[:]
		}
		return marker, marker.Digest == nil
	}
	return nil, false
}

func (b Batch) Canonical() ([]byte, error) { return json.Marshal(b) }
