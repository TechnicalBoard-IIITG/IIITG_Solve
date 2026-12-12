package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"iiitgsolve/backend/internal/problems"
	"math/big"
	"net/mail"
	"strings"
)

var ErrDenied = errors.New("verification denied")

func Email(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	a, err := mail.ParseAddress(email)
	if err != nil || a.Address != email || !strings.HasSuffix(email, "@iiitg.ac.in") || strings.Count(email, "@") != 1 || len(email) > 254 {
		return "", ErrDenied
	}
	return email, nil
}

func secret() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b), err
}

func digest(s string) []byte { d := sha256.Sum256([]byte(s)); return d[:] }

func codeDigest(browser, code string) []byte {
	h := hmac.New(sha256.New, []byte(browser))
	h.Write([]byte(code))
	return h.Sum(nil)
}

type Service struct {
	ClosedBeta    bool
	MockRunURL    string
	ValidatorURL  string
	Store         *problems.Store
	DB            *sql.DB
	Deliver       func(context.Context, string, string) error
	SecureCookies bool
}

// Issue returns a browser secret only for a newly delivered code.
func (s Service) Issue(ctx context.Context, raw string) (string, error) {
	email, err := Email(raw)
	if err != nil {
		return "", nil
	}
	browser, err := secret()
	if err != nil {
		return "", err
	}
	n, err := rand.Int(rand.Reader, big.NewInt(100000000))
	if err != nil {
		return "", err
	}
	code := fmt.Sprintf("%08d", n)
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	// Serialise the global delivery budget across API instances.
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(240301)"); err != nil {
		return "", err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM otp_challenges WHERE expires_at <= now()"); err != nil {
		return "", err
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO otp_challenges(email,browser_digest,code_digest,expires_at)
 SELECT $1,$2,$3,now()+interval '10 minutes'
 WHERE (SELECT count(*) FROM otp_challenges WHERE issued_at > now()-interval '1 minute') < 60
 ON CONFLICT(email) DO UPDATE SET browser_digest=excluded.browser_digest,code_digest=excluded.code_digest,
 issued_at=now(),expires_at=excluded.expires_at,attempts=0
 WHERE otp_challenges.issued_at <= now()-interval '1 minute'`, email, digest(browser), codeDigest(browser, code))
	if err != nil {
		return "", err
	}
	rows, err := result.RowsAffected()
	if err != nil || rows == 0 {
		return "", err
	}
	if err = tx.Commit(); err != nil {
		return "", err
	}
	if err = s.Deliver(ctx, email, code); err != nil {
		return "", err
	}
	return browser, nil
}

// Consume runs inside the transaction which grants the session. Wrong codes must
// commit their attempt counter, even though the caller rejects the login.
func consume(ctx context.Context, tx *sql.Tx, email, browser, code string) error {
	var expected []byte
	err := tx.QueryRowContext(ctx, `UPDATE otp_challenges SET attempts=attempts+1 WHERE email=$1 AND browser_digest=$2
 AND expires_at>clock_timestamp() AND attempts<5 RETURNING code_digest`, email, digest(browser)).Scan(&expected)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrDenied
	}
	if err != nil {
		return err
	}
	if !hmac.Equal(expected, codeDigest(browser, code)) {
		return ErrDenied
	}
	_, err = tx.ExecContext(ctx, "DELETE FROM otp_challenges WHERE email=$1", email)
	return err
}
