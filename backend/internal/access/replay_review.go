package access

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"iiitgsolve/backend/internal/replay"
)

type replayReviewSnapshot struct {
	Seq        int64                  `json:"seq"`
	LastSeq    int64                  `json:"last_seq"`
	Models     map[string]string      `json:"models"`
	Incomplete bool                   `json:"incomplete"`
	Submission *replayReviewMark      `json:"submission,omitempty"`
	Timeline   []replay.TimelineEntry `json:"timeline"`
	Previous   *string                `json:"previous_source,omitempty"`
	Hold       string                 `json:"hold"`
}

type replayReviewMark struct {
	Model        string `json:"model"`
	SourceSHA256 string `json:"source_sha256,omitempty"`
	ReceiptID    string `json:"receipt_id,omitempty"`
	Status       string `json:"status"`
}

func (s Service) reviewReplay(r *http.Request, session []byte) (any, error) {
	query := r.URL.Query()
	var seq int64
	if query.Has("seq") {
		var err error
		seq, err = strconv.ParseInt(query.Get("seq"), 10, 64)
		if err != nil || seq < 0 {
			return nil, invalid
		}
	}
	id := chi.URLParam(r, "id")
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	return s.run(ctx, session, "integrity.review", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		var last int64
		var hold string
		err := tx.QueryRowContext(ctx, `SELECT r.last_seq,coalesce(h.reason,'') FROM replay_sessions r
 LEFT JOIN replay_holds h ON h.session_id=r.id WHERE r.id=$1 AND r.purge_started_at IS NULL FOR SHARE OF r`, id).Scan(&last, &hold)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, missing
		}
		if err != nil {
			return nil, err
		}
		if !query.Has("seq") {
			seq = last
		}
		if seq > last {
			return nil, invalid
		}

		checkpoint, err := replayCheckpoint(ctx, tx, id, seq)
		if err != nil {
			return nil, err
		}
		chunks, err := replayChunks(ctx, tx, id, checkpoint.Seq, seq)
		if err != nil {
			return nil, err
		}
		snapshot, err := replay.Seek(ctx, chunks, seq, checkpoint, s.Store.OpenReplay)
		if err != nil {
			return nil, err
		}
		result := replayReviewSnapshot{
			Seq: seq, LastSeq: last, Models: snapshot.Models, Incomplete: snapshot.Incomplete,
			Timeline: snapshot.Timeline, Previous: snapshot.Previous, Hold: hold,
		}
		if snapshot.Submission != nil {
			result.Submission, err = replayReceiptCheck(ctx, tx, id, *snapshot.Submission)
			if err != nil {
				return nil, err
			}
		}
		if err := record(ctx, tx, a, "replay.read", "replay_session", id, "", strconv.FormatInt(seq, 10), "integrity_review"); err != nil {
			return nil, err
		}
		return result, nil
	})
}

func replayReceiptCheck(ctx context.Context, tx *sql.Tx, id string, marker replay.Marker) (*replayReviewMark, error) {
	result := &replayReviewMark{Model: marker.Model, SourceSHA256: hex.EncodeToString(marker.Digest), Status: "unlinked"}
	var digest []byte
	var language, status string
	err := tx.QueryRowContext(ctx, `SELECT c.submission_id,c.source_sha256,c.status,s.language
 FROM replay_checks c JOIN submissions s ON s.id=c.submission_id
 WHERE c.session_id=$1 AND c.marker_seq=$2`, id, marker.Seq).Scan(&result.ReceiptID, &digest, &status, &language)
	if errors.Is(err, sql.ErrNoRows) {
		return result, nil
	}
	if err != nil {
		return nil, err
	}
	switch {
	case status == "version_changed":
		result.Status = status
	case marker.Digest == nil:
		result.Status = "incomplete"
	case language == marker.Model && bytes.Equal(marker.Digest, digest):
		result.Status = "match"
	default:
		result.Status = "mismatch"
	}
	return result, nil
}

type replayReviewItem struct {
	ID      string    `json:"id"`
	Target  string    `json:"target_id"`
	Started time.Time `json:"started_at"`
	Hold    string    `json:"hold"`
}

func (s Service) replayReviewList(r *http.Request, session []byte) (any, error) {
	before := r.URL.Query().Get("before")
	if before != "" && !uuidPattern.MatchString(before) {
		return nil, invalid
	}
	return s.run(r.Context(), session, "integrity.review", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		rows, err := tx.QueryContext(ctx, `SELECT r.id,r.target_id,r.started_at,coalesce(h.reason,'') FROM replay_sessions r
 LEFT JOIN replay_holds h ON h.session_id=r.id WHERE r.purge_started_at IS NULL
 AND ($1='' OR (r.started_at,r.id)<(SELECT started_at,id FROM replay_sessions WHERE id=nullif($1,'')::uuid))
 ORDER BY r.started_at DESC,r.id DESC LIMIT 50`, before)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		items := []replayReviewItem{}
		for rows.Next() {
			var item replayReviewItem
			if err := rows.Scan(&item.ID, &item.Target, &item.Started, &item.Hold); err != nil {
				return nil, err
			}
			items = append(items, item)
		}
		return items, rows.Err()
	})
}

func replayCheckpoint(ctx context.Context, tx *sql.Tx, id string, seq int64) (replay.Checkpoint, error) {
	var checkpoint replay.Checkpoint
	var state []byte
	err := tx.QueryRowContext(ctx, `SELECT seq,models,incomplete FROM replay_checkpoints
 WHERE session_id=$1 AND seq<=$2 ORDER BY seq DESC LIMIT 1`, id, seq-replay.TimelineLimit).Scan(&checkpoint.Seq, &state, &checkpoint.Incomplete)
	if errors.Is(err, sql.ErrNoRows) {
		return checkpoint, nil
	}
	if err != nil {
		return checkpoint, err
	}
	return checkpoint, json.Unmarshal(state, &checkpoint.Models)
}

func replayChunks(ctx context.Context, tx *sql.Tx, id string, after, seq int64) ([]replay.Chunk, error) {
	// Include the first chunk after the requested position so a seek into a
	// missing sequence can be distinguished from a seek beyond the recording.
	rows, err := tx.QueryContext(ctx, `SELECT object_key, first_seq, last_seq, digest
 FROM replay_batches WHERE session_id=$1 AND last_seq>$2 AND previous_seq<$3 ORDER BY first_seq`, id, after, seq)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var chunks []replay.Chunk
	for rows.Next() {
		var chunk replay.Chunk
		if err := rows.Scan(&chunk.Key, &chunk.First, &chunk.Last, &chunk.Digest); err != nil {
			return nil, err
		}
		chunks = append(chunks, chunk)
	}
	return chunks, rows.Err()
}
