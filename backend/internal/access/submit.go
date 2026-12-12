package access

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"strings"
	"time"
)

func (s Service) submit(ctx context.Context, token []byte, key string, in submissionInput) (any, error) {
	if !in.valid() || !uuidPattern.MatchString(key) {
		return nil, invalid
	}
	key = strings.ToLower(key)
	in.EventID = strings.ToLower(in.EventID)
	sourceHash := sha256.Sum256([]byte(in.Source))
	if l := in.Replay; l != nil && (!uuidPattern.MatchString(l.Session) || l.Ack < 0 || l.Digest != hex.EncodeToString(sourceHash[:])) {
		return nil, invalid
	}
	digest := in.digest()
	return s.run(ctx, token, "", false, func(ctx context.Context, tx *sql.Tx, a actor) (any, error) {
		var received time.Time
		if err := tx.QueryRowContext(ctx, "SELECT transaction_timestamp()").Scan(&received); err != nil {
			return nil, err
		}
		prior, err := priorReceipt(ctx, tx, a.id, key, digest)
		if err != nil || prior != nil {
			return prior, err
		}
		target, err := targetAt(ctx, tx, a.id, in.EventID, &received)
		if err != nil {
			return nil, err
		}
		// Acknowledgement may lag behind submission, but beta entrants must
		// already have accepted the monitoring notice for this target.
		if s.ClosedBeta && in.Replay == nil {
			return nil, invalid
		}
		var id string
		err = tx.QueryRowContext(ctx, `INSERT INTO submission_sources(owner_id,source_code) VALUES($1,$2) RETURNING id`, a.id, in.Source).Scan(&id)
		if err != nil {
			return nil, err
		}
		var r receipt
		err = tx.QueryRowContext(ctx, `INSERT INTO submissions(id,owner_id,membership_month,event_id,version_id,language,received_at,idempotency_key,request_digest,source_sha256,contest_slot_id,submitted_version,evaluation_version)
 VALUES($1,$2,date_trunc('month',$10::timestamptz AT TIME ZONE 'Asia/Kolkata')::date,$4,$5,$6,$3,$7,$8,$9,$11,$12,$12)
 RETURNING id,event_id,submitted_version,received_at,state`, id, a.id, received, in.EventID, target.version, in.Language, key, digest, sourceHash[:], target.membershipAt, target.contestSlot, target.activeVersion).Scan(&r.ID, &r.EventID, &r.VersionID, &r.ReceivedAt, &r.State)
		if err != nil {
			return nil, err
		}
		if l := in.Replay; l != nil {
			res, err := tx.ExecContext(ctx, `INSERT INTO submission_replays(submission_id,session_id,owner_id,target_id,last_ack)
 SELECT $1,id,owner_id,target_id,$5 FROM replay_sessions rs WHERE id=$2 AND owner_id=$3 AND target_id=$4 AND purge_started_at IS NULL
 AND ($5::bigint=0 OR EXISTS(SELECT FROM replay_batches WHERE session_id=rs.id AND last_seq=$5))`, id, l.Session, a.id, in.EventID, l.Ack)
			if err != nil {
				return nil, err
			}
			if n, _ := res.RowsAffected(); n != 1 {
				return nil, invalid
			}
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO submission_outbox(submission_id) VALUES($1)`, id)
		return r, err
	})
}
