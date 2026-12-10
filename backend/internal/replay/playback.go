package replay

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
)

// Chunk identifies a private replay object and its committed sequence range.
type Chunk struct {
	Key         string
	First, Last int64
	Digest      []byte
}

// Snapshot gives the known model sources after Seq. An absent model has no
// reliable baseline. Incomplete records gaps encountered through this position.
type Snapshot struct {
	Seq        int64
	Models     map[string]string
	Incomplete bool
	Submission *Marker
	Timeline   []TimelineEntry
	Previous   *string
}

type TimelineEntry struct {
	Seq        int64  `json:"seq"`
	End        int64  `json:"end_seq,omitempty"`
	Elapsed    int64  `json:"elapsed_ms"`
	Kind       string `json:"kind"`
	Model      string `json:"model,omitempty"`
	Incomplete bool   `json:"incomplete,omitempty"`
}

const TimelineLimit = 48
const CheckpointInterval = 256

type Checkpoint struct {
	Seq        int64
	Models     map[string]string
	Incomplete bool
}

func (s *Snapshot) addEntry(entry TimelineEntry) {
	if len(s.Timeline) == 2*TimelineLimit {
		copy(s.Timeline, s.Timeline[TimelineLimit:])
		s.Timeline = s.Timeline[:TimelineLimit]
	}
	s.Timeline = append(s.Timeline, entry)
}

var ErrPosition = errors.New("replay position out of range")

// Seek reconstructs a position from committed chunks in ascending sequence
// order, starting just after a trusted checkpoint from ingestion. open reads
// the private gzip object for a chunk. A zero checkpoint starts from scratch.
func Seek(ctx context.Context, chunks []Chunk, seq int64, checkpoint Checkpoint, open func(context.Context, string) (io.ReadCloser, error)) (Snapshot, error) {
	result := Snapshot{Seq: seq, Models: map[string]string{}, Timeline: []TimelineEntry{}}
	if seq == 0 {
		return result, nil
	}
	if seq <= checkpoint.Seq || len(chunks) == 0 || seq > chunks[len(chunks)-1].Last {
		return Snapshot{}, ErrPosition
	}

	if checkpoint.Models != nil {
		result.Models = maps.Clone(checkpoint.Models)
	}
	result.Incomplete = checkpoint.Incomplete
	previous := checkpoint.Seq
	for _, chunk := range chunks {
		if chunk.First <= previous || chunk.Last < chunk.First || chunk.Last-chunk.First >= 64 {
			return Snapshot{}, Invalid
		}
		if chunk.First != previous+1 {
			clear(result.Models)
			result.Incomplete = true
			result.addEntry(TimelineEntry{Seq: previous + 1, End: chunk.First - 1, Kind: "missing", Incomplete: true})
		}
		if seq < chunk.First {
			return result.recent(), nil
		}
		batch, err := readChunk(ctx, chunk, open)
		if err != nil {
			return Snapshot{}, fmt.Errorf("read replay batch at sequence %d: %w", chunk.First, err)
		}
		for _, event := range batch.Events {
			if event.Seq == seq && (event.Kind == "edit" || event.Kind == "snapshot") {
				if before, known := result.Models[event.Model]; known {
					result.Previous = &before
				}
			}
			marker, incomplete := event.reconstruct(result.Models)
			result.Incomplete = result.Incomplete || incomplete
			result.addEntry(TimelineEntry{Seq: event.Seq, Elapsed: event.Elapsed, Kind: event.Kind, Model: event.Model, Incomplete: incomplete})
			if event.Seq == seq {
				result.Submission = marker
				return result.recent(), nil
			}
		}
		previous = chunk.Last
	}
	return Snapshot{}, ErrPosition
}

func (s Snapshot) recent() Snapshot {
	s.Timeline = s.Timeline[max(0, len(s.Timeline)-TimelineLimit):]
	return s
}

func readChunk(ctx context.Context, chunk Chunk, open func(context.Context, string) (io.ReadCloser, error)) (Batch, error) {
	var batch Batch
	if err := ctx.Err(); err != nil {
		return batch, err
	}
	object, err := open(ctx, chunk.Key)
	if err != nil {
		return batch, err
	}
	defer object.Close()

	compressed, err := gzip.NewReader(object)
	if err != nil {
		return batch, err
	}
	defer compressed.Close()

	// Canonical JSON can expand input characters into six-byte escapes.
	const maxCanonicalBytes = 6 * (512 << 10)
	data, err := io.ReadAll(io.LimitReader(compressed, maxCanonicalBytes+1))
	if err != nil {
		return batch, err
	}
	digest := sha256.Sum256(data)
	if len(data) > maxCanonicalBytes || !bytes.Equal(digest[:], chunk.Digest) ||
		json.Unmarshal(data, &batch) != nil || batch.Validate() != nil ||
		batch.First != chunk.First || batch.Events[len(batch.Events)-1].Seq != chunk.Last {
		return Batch{}, Invalid
	}
	return batch, nil
}
