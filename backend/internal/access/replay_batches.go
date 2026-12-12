package access

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/go-chi/chi/v5"
	"iiitgsolve/backend/internal/replay"
	"log"
	"net/http"
	"time"
)

func (s Service) replayBatch(r *http.Request, t []byte) (any, error) {
	var b replay.Batch
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	if b.Validate() != nil {
		return nil, invalid
	}
	data, err := b.Canonical()
	if err != nil {
		return nil, invalid
	}
	digest := sha256.Sum256(data)
	id := chi.URLParam(r, "id")
	end := b.Events[len(b.Events)-1].Seq
	result, err := s.run(r.Context(), t, "", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		var previous, stored int64
		var state []byte
		var within bool
		err := tx.QueryRowContext(ctx, `SELECT rs.last_seq,rs.models,rs.stored_bytes,now()<e.closes_at+interval '24 hours'
 FROM replay_sessions rs JOIN event_targets x ON x.target_id=rs.target_id JOIN event_operations e ON e.id=x.event_id
 WHERE rs.id=$1 AND rs.owner_id=$2 AND rs.purge_started_at IS NULL FOR NO KEY UPDATE OF rs`, id, a.id).Scan(&previous, &state, &stored, &within)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, missing
		}
		if err != nil {
			return nil, err
		}
		ack := map[string]int64{"last_seq": end}
		if b.First <= previous {
			var prior []byte
			err = tx.QueryRowContext(ctx, "SELECT digest FROM replay_batches WHERE session_id=$1 AND first_seq=$2", id, b.First).Scan(&prior)
			if errors.Is(err, sql.ErrNoRows) || err == nil && !bytes.Equal(prior, digest[:]) {
				return nil, conflict
			}
			return ack, err
		}
		if !within || stored+int64(len(data)) > 64<<20 {
			return nil, conflict
		}
		models := map[string]string{}
		if err = json.Unmarshal(state, &models); err != nil {
			return nil, err
		}
		markers, gap := b.Reconstruct(models, b.First != previous+1)
		state, err = json.Marshal(models)
		if err != nil {
			return nil, err
		}
		key := fmt.Sprintf("replay/%s/%d-%x.json.gz", id, b.First, digest)
		if err = s.Store.PutReplay(ctx, key, data); err != nil {
			return nil, err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO replay_batches(session_id,first_seq,last_seq,previous_seq,digest,object_key) VALUES($1,$2,$3,$4,$5,$6)`, id, b.First, end, previous, digest[:], key)
		if err != nil {
			return nil, err
		}
		for _, m := range markers {
			_, err = tx.ExecContext(ctx, `INSERT INTO replay_markers(session_id,attempt,seq,model,source_digest) VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING`, id, m.Attempt, m.Seq, m.Model, m.Digest)
			if err != nil {
				return nil, err
			}
		}
		_, err = tx.ExecContext(ctx, `UPDATE replay_sessions SET last_seq=$2,models=$3,incomplete=incomplete OR $4,stored_bytes=stored_bytes+$5 WHERE id=$1`, id, end, state, gap, len(data))
		if err != nil {
			return nil, err
		}
		// Keep total checkpoint data within the recorded byte budget.
		if end/replay.CheckpointInterval != previous/replay.CheckpointInterval {
			_, err := tx.ExecContext(ctx, `INSERT INTO replay_checkpoints(session_id,seq,models,incomplete,recorded_bytes)
 SELECT id,last_seq,models,incomplete,stored_bytes FROM replay_sessions WHERE id=$1
 AND stored_bytes-coalesce((SELECT recorded_bytes FROM replay_checkpoints
 WHERE session_id=$1 ORDER BY seq DESC LIMIT 1),0)>=octet_length(models)`, id)
			if err != nil {
				return nil, err
			}
		}
		return ack, nil
	})
	// Record conflicting batches and failed writes after the ingest transaction rolls back.
	if err != nil && !errors.Is(err, missing) && !errors.Is(err, unavailable) {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), time.Second)
		defer cancel()
		if _, metricErr := s.DB.ExecContext(ctx, "UPDATE operational_health SET replay_failures=replay_failures+1,last_replay_failure=now()"); metricErr != nil {
			log.Print("replay ingestion failure counter unavailable")
		}
	}
	return result, err
}
