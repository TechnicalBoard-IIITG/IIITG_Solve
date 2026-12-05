package access

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"strings"
	"time"
)

func (s Service) submit(ctx context.Context, token []byte, key string, in submissionInput) (any, error) {
	if !in.valid() || !uuidPattern.MatchString(key) {
		return nil, invalid
	}
	key = strings.ToLower(key)
	in.EventID = strings.ToLower(in.EventID)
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
		var id string
		err = tx.QueryRowContext(ctx, `INSERT INTO submission_sources(owner_id,source_code) VALUES($1,$2) RETURNING id`, a.id, in.Source).Scan(&id)
		if err != nil {
			return nil, err
		}
		sourceHash := sha256.Sum256([]byte(in.Source))
		var r receipt
		err = tx.QueryRowContext(ctx, `INSERT INTO submissions(id,owner_id,membership_month,event_id,version_id,language,received_at,idempotency_key,request_digest,source_sha256,contest_slot_id,submitted_version,evaluation_version)
 VALUES($1,$2,date_trunc('month',$10::timestamptz AT TIME ZONE 'Asia/Kolkata')::date,$4,$5,$6,$3,$7,$8,$9,$11,$12,$12)
 RETURNING id,event_id,submitted_version,received_at,state`, id, a.id, received, in.EventID, target.version, in.Language, key, digest, sourceHash[:], target.membershipAt, target.contestSlot, target.activeVersion).Scan(&r.ID, &r.EventID, &r.VersionID, &r.ReceivedAt, &r.State)
		if err != nil {
			return nil, err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO submission_outbox(submission_id) VALUES($1)`, id)
		return r, err
	})
}
