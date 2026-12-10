package replay

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"testing"
)

func TestSeekReconstructsThroughGaps(t *testing.T) {
	initial, restored := "x😀", "restored"
	attempt := "e6985c3c-e648-4128-8580-e0a7a18391cb"
	first, firstObject := playbackChunk(t, "first", Batch{First: 1, Events: []Event{
		{Seq: 1, Kind: "snapshot", Model: "python", Source: &initial},
		{Seq: 2, Kind: "edit", Model: "python", Changes: []Change{{Offset: 1, Delete: 2, Text: "猫"}}},
		{Seq: 3, Kind: "submit", Model: "python", Attempt: attempt},
	}})
	second, secondObject := playbackChunk(t, "second", Batch{First: 5, Events: []Event{
		{Seq: 5, Kind: "submit", Model: "python", Attempt: "052730b0-c24a-4fa9-84a2-f0601966e4b3"},
		{Seq: 6, Kind: "snapshot", Model: "cpp", Source: &restored},
	}})
	objects := map[string][]byte{"first": firstObject, "second": secondObject}
	for _, tc := range []struct {
		seq        int64
		model      string
		source     string
		incomplete bool
		submission bool
		reads      int
	}{
		{seq: 0},
		{seq: 1, model: "python", source: "x😀", reads: 1},
		{seq: 3, model: "python", source: "x猫", submission: true, reads: 1},
		{seq: 4, incomplete: true, reads: 1},
		{seq: 5, incomplete: true, submission: true, reads: 2},
		{seq: 6, model: "cpp", source: restored, incomplete: true, reads: 2},
	} {
		reads := 0
		got, err := Seek(context.Background(), []Chunk{first, second}, tc.seq, Checkpoint{}, func(_ context.Context, key string) (io.ReadCloser, error) {
			reads++
			return io.NopCloser(bytes.NewReader(objects[key])), nil
		})
		if err != nil || got.Seq != tc.seq || got.Incomplete != tc.incomplete || reads != tc.reads {
			t.Fatalf("seek %d returned %+v after %d reads, error %v", tc.seq, got, reads, err)
		}
		if tc.model == "" && len(got.Models) != 0 || tc.model != "" && (len(got.Models) != 1 || got.Models[tc.model] != tc.source) {
			t.Fatalf("seek %d returned unexpected models: %v", tc.seq, got.Models)
		}
		if (got.Submission != nil) != tc.submission {
			t.Fatalf("seek %d returned unexpected submission: %+v", tc.seq, got.Submission)
		}
		if got.Submission != nil {
			if tc.model == "" {
				if got.Submission.Digest != nil {
					t.Fatal("submission after a gap had a digest without a baseline")
				}
			} else if digest := sha256.Sum256([]byte(tc.source)); !bytes.Equal(got.Submission.Digest, digest[:]) {
				t.Fatal("submission digest did not match reconstructed source")
			}
		}
	}
}

func TestSeekRejectsUnverifiedChunks(t *testing.T) {
	chunk, object := playbackChunk(t, "chunk", Batch{First: 1, Events: []Event{{Seq: 1, Kind: "focus"}}})
	for _, tc := range []struct {
		name  string
		chunk Chunk
		data  []byte
		seq   int64
		err   error
	}{
		{"different digest", Chunk{First: 1, Last: 1, Digest: make([]byte, sha256.Size)}, object, 1, Invalid},
		{"different sequence range", Chunk{First: 1, Last: 2, Digest: chunk.Digest}, object, 1, Invalid},
		{"seek beyond recording", chunk, object, 2, ErrPosition},
		{"truncated object", chunk, object[:len(object)-1], 1, io.ErrUnexpectedEOF},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Seek(context.Background(), []Chunk{tc.chunk}, tc.seq, Checkpoint{}, func(context.Context, string) (io.ReadCloser, error) {
				return io.NopCloser(bytes.NewReader(tc.data)), nil
			})
			if !errors.Is(err, tc.err) {
				t.Fatalf("got %v, want %v", err, tc.err)
			}
		})
	}
}

func playbackChunk(t *testing.T, key string, batch Batch) (Chunk, []byte) {
	t.Helper()
	data, err := batch.Canonical()
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	z := gzip.NewWriter(&buf)
	if _, err := z.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(data)
	return Chunk{Key: key, First: batch.First, Last: batch.Events[len(batch.Events)-1].Seq, Digest: digest[:]}, buf.Bytes()
}

func TestSeekUsesCheckpointAndCapturesDiffBaseline(t *testing.T) {
	checkpoint := Checkpoint{Seq: 256, Models: map[string]string{"cpp": "old\n", "python": ""}, Incomplete: true}
	chunk, object := playbackChunk(t, "after", Batch{First: 257, Events: []Event{
		{Seq: 257, Kind: "edit", Model: "cpp", Changes: []Change{{Offset: 0, Delete: 3, Text: "new"}}},
	}})
	fromObject := func(_ context.Context, key string) (io.ReadCloser, error) {
		if key != "after" {
			t.Fatalf("loaded object %q before checkpoint", key)
		}
		return io.NopCloser(bytes.NewReader(object)), nil
	}
	got, err := Seek(context.Background(), []Chunk{chunk}, 257, checkpoint, fromObject)
	if err != nil || !got.Incomplete || got.Models["cpp"] != "new\n" || got.Previous == nil || *got.Previous != "old\n" {
		t.Fatalf("seek returned %+v, error %v", got, err)
	}
	if len(got.Timeline) != 1 || got.Timeline[0].Kind != "edit" || got.Timeline[0].Incomplete {
		t.Fatalf("unexpected timeline: %+v", got.Timeline)
	}
	if checkpoint.Models["cpp"] != "old\n" {
		t.Fatal("seek mutated the checkpoint")
	}
}
