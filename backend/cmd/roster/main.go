// Command roster imports authorised CSV updates from stdin in one transaction.
package main

import (
	"context"
	"database/sql"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	_ "github.com/lib/pq"
	"iiitgsolve/backend/internal/auth"
)

func run(ctx context.Context, db *sql.DB, input io.Reader) error {
	r := csv.NewReader(input)
	header, err := r.Read()
	if err != nil || !slices.Equal(header, []string{"email", "roll_number", "active", "effective_month", "study_year"}) {
		return errors.New("expected email,roll_number,active,effective_month,study_year header")
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	seen := map[string]bool{}
	for row := 2; ; row++ {
		v, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("invalid CSV row %d", row)
		}
		email, emailErr := auth.Email(v[0])
		active, activeErr := strconv.ParseBool(v[2])
		month, dateErr := time.Parse("2006-01-02", v[3])
		year, yearErr := strconv.Atoi(v[4])
		if emailErr != nil || activeErr != nil || dateErr != nil || month.Day() != 1 || yearErr != nil || year < 1 || year > 4 || strings.TrimSpace(v[1]) == "" || seen[email] {
			return fmt.Errorf("invalid or repeated entry on row %d", row)
		}
		seen[email] = true
		var id string
		err = tx.QueryRowContext(ctx, `INSERT INTO student_roster(email,roll_number,active) VALUES($1,$2,$3)
   ON CONFLICT(email) DO UPDATE SET active=excluded.active,verified_at=now()
   WHERE student_roster.roll_number=excluded.roll_number RETURNING id`, email, v[1], active).Scan(&id)
		if err != nil {
			return fmt.Errorf("roster identity conflict or database failure on row %d", row)
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO roster_years(roster_id,effective_month,study_year) VALUES($1,$2,$3)
  ON CONFLICT(roster_id,effective_month) DO UPDATE SET study_year=excluded.study_year WHERE roster_years.study_year=excluded.study_year`, id, v[3], year)
		if err != nil {
			return err
		}
		rows, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if rows != 1 {
			return fmt.Errorf("existing month has a different verified year on row %d", row)
		}
		if !active {
			if _, err = tx.ExecContext(ctx, `DELETE FROM sessions USING users WHERE users.email=$1 AND sessions.user_id=users.id`, email); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func main() {
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err = run(context.Background(), db, os.Stdin); err != nil {
		log.Fatal(err)
	}
}
