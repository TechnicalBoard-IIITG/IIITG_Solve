package judge

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"iiitgsolve/backend/internal/auth"
	"iiitgsolve/backend/internal/problems"
)

// Requires an empty migrated database with the development grants.
func TestArchivePractice(t *testing.T) {
	if os.Getenv("PGDATABASE") != "iiitgsolve_portal_test" {
		t.Skip("requires a dedicated portal fixture database")
	}
	openDB := func(role string) *sql.DB {
		db, err := sql.Open("postgres", "sslmode=disable")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { db.Close() })
		db.SetMaxOpenConns(1)
		if role != "" {
			if _, err = db.Exec("SET ROLE " + role); err != nil {
				t.Fatal(err)
			}
		}
		return db
	}
	db := openDB("")
	var empty bool
	if err := db.QueryRow("SELECT NOT EXISTS(SELECT FROM users)").Scan(&empty); err != nil || !empty {
		t.Fatal("requires empty fixture", err)
	}
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	value := func(query string, args ...any) string {
		t.Helper()
		var v string
		if err := db.QueryRow(query, args...).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	pkg := problems.Package{Title: "Triangle", Statement: "Find the sum.", Constraints: "Positive integers", Editorial: "Use the triangle formula.",
		Division: "junior", Difficulty: "easy", Topics: []string{"math"}, Interface: "stdin", Provenance: "fixture",
		Templates: map[string]problems.Template{"python": {Starter: "pass"}, "cpp": {Starter: "int main(){}"}},
		Cases:     []problems.Case{{Kind: "example", Input: "3", Expected: "6"}, {Kind: "hidden", Input: "7", Expected: "28"}, {Kind: "boundary", Input: "0", Expected: "0"}},
		Limits:    problems.Limits{TimeMS: 1000, MemoryMiB: 64, OutputBytes: 1024}, Reference: []byte{1}, Oracle: []byte{2}, ReferenceSource: "reference", OracleSource: "oracle"}
	body, err := json.Marshal(pkg)
	if err != nil {
		t.Fatal(err)
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(body))
	objects := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, digest+".json") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Last-Modified", time.Now().UTC().Format(http.TimeFormat))
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		w.Write(body)
	}))
	defer objects.Close()
	store, err := problems.NewStore(strings.TrimPrefix(objects.URL, "http://"), "fixtures", "local", "local", false)
	if err != nil {
		t.Fatal(err)
	}
	exec(`INSERT INTO users(email) VALUES ('junior@iiitg.ac.in'),('senior@iiitg.ac.in'),('staff@iiitg.ac.in');
 INSERT INTO student_roster(email,roll_number,active) SELECT email,email,true FROM users;
 INSERT INTO roster_years SELECT id,'2000-01-01',CASE WHEN email LIKE 'senior%' THEN 3 ELSE 1 END FROM student_roster;
 INSERT INTO sessions SELECT sha256(convert_to(split_part(email,'@',1),'UTF8')),id,now()+interval '1 hour' FROM users;
 INSERT INTO user_roles SELECT id,'coordinator' FROM users WHERE email LIKE 'staff%';
 INSERT INTO problem_drafts(author_id,statement) SELECT id,'fixture' FROM users WHERE email LIKE 'staff%';`)
	exec(`INSERT INTO problem_versions(draft_id,revision,digest,title,division,difficulty,topics,author_id)
 SELECT id,1,$1,'Triangle','junior','easy','{math}',author_id FROM problem_drafts`, digest)
	exec(`INSERT INTO problem_validations(version_id,passed,report) SELECT id,true,'{}' FROM problem_versions;
 INSERT INTO problem_approvals(version_id,author_id,reviewer_id) SELECT v.id,v.author_id,u.id FROM problem_versions v,users u WHERE u.email LIKE 'senior%';
 INSERT INTO daily_events(division,local_date,policy_id,opens_at,closes_at,state,published_at)
 SELECT division,(now() AT TIME ZONE 'Asia/Kolkata')::date,id,now()-interval '1 hour',now()+interval '1 hour','open',now() FROM daily_policies WHERE division='junior';
 INSERT INTO daily_assignments(event_id,division,draft_id,version_id,method,algorithm,candidate_count)
 SELECT e.id,e.division,v.draft_id,v.id,'weighted_random','fixture',1 FROM daily_events e,problem_versions v;`)
	id := value("SELECT id FROM daily_events")
	month := value("SELECT to_char(local_date,'YYYY-MM') FROM daily_events")
	r := chi.NewRouter()
	auth.Service{DB: openDB("iiitgsolve_api"), Store: store}.Register(r)
	csrf := map[string]string{}
	call := func(user, method, path, body, key string, status int) map[string]any {
		t.Helper()
		req := httptest.NewRequest(method, "/api/v1/"+path, strings.NewReader(body))
		req.AddCookie(&http.Cookie{Name: "iiitgsolve_session", Value: user})
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-CSRF-Token", csrf[user])
		req.Header.Set("Idempotency-Key", key)
		res := httptest.NewRecorder()
		r.ServeHTTP(res, req)
		if res.Code != status {
			t.Fatalf("%s %s as %s: got %d %s", method, path, user, res.Code, res.Body.String())
		}
		if status >= 400 {
			return nil
		}
		var data any
		if err := json.Unmarshal(res.Body.Bytes(), &data); err != nil {
			t.Fatal(err)
		}
		if m, ok := data.(map[string]any); ok {
			return m
		}
		return map[string]any{"rows": data}
	}
	for _, u := range []string{"junior", "senior", "staff"} {
		csrf[u] = call(u, "GET", "me", "", "", 200)["csrf"].(string)
	}
	get := func(user, path string) map[string]any { return call(user, "GET", path, "", "", 200) }
	key := "00000000-0000-4000-8000-000000000001"
	solution := fmt.Sprintf(`{"event_id":"%s","language":"python","source":"print(6)"}`, id)
	if _, ok := get("junior", "events/"+id+"/problem")["editorial"]; ok {
		t.Fatal("live editorial exposed")
	}
	call("junior", "GET", "archive/"+id, "", "", 404)
	call("junior", "POST", "practice", solution, key, 404)
	call("junior", "GET", "admin/health", "", "", 403)
	call("junior", "POST", "replay/sessions", fmt.Sprintf(`{"id":"%s","event_id":"%s","accepted":true,"notice_version":1}`, key, id), "", 200)
	// The object fixture serves the problem but rejects replay uploads.
	call("junior", "POST", "replay/"+key+"/batches", `{"first_seq":1,"events":[{"kind":"focus","seq":1,"elapsed_ms":0}]}`, "", 500)
	call("junior", "POST", "submissions", solution, key, 202)
	exec("UPDATE daily_events SET closes_at=now()")
	call("senior", "GET", "archive/"+id, "", "", 404)
	call("senior", "POST", "practice", solution, key, 404)
	item := get("junior", "archive/"+id)
	if item["editorial"] != pkg.Editorial || len(item["examples"].([]any)) != 1 || item["templates"] != nil {
		t.Fatal("incorrect archive projection", item)
	}
	if len(get("junior", "archive?month="+month)["rows"].([]any)) != 1 {
		t.Fatal("closed archive missing")
	}
	call("junior", "POST", "submissions", solution, "00000000-0000-4000-8000-000000000002", 404)
	practice := call("junior", "POST", "practice", solution, key, 202)["id"].(string)
	if call("junior", "POST", "practice", solution, key, 202)["id"] != practice {
		t.Fatal("duplicate practice receipt")
	}
	call("junior", "POST", "practice", strings.Replace(solution, "print(6)", "pass", 1), key, 409)
	call("senior", "GET", "practice/"+practice, "", "", 404)
	exec("UPDATE submission_outbox SET available_at=now()-interval '10 minutes' WHERE practice_id IS NOT NULL")
	exec(`SET ROLE iiitgsolve_worker; UPDATE operational_health SET worker_mode='enabled',worker_seen=now()-interval '2 minutes'; RESET ROLE;
    SET ROLE iiitgsolve_scheduler; UPDATE operational_health SET scheduler_seen=now(),scheduler_ok=true; RESET ROLE;`)
	health := get("staff", "admin/health")
	if health["queue_p95_ms"] != nil || health["queue_alert"] != true {
		t.Fatal("unclaimed job did not raise a queue alert", health)
	}
	if health["worker"] != "stale" || health["scheduler"] != "healthy" || health["replay_failures"] != float64(1) {
		t.Fatal("health telemetry missing", health)
	}
	if len(health["jobs"].([]any)) != 1 || len(health["releases"].([]any)) != 1 {
		t.Fatal("health findings missing", health)
	}

	var executions atomic.Int32
	remote := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			var in caseRequest
			if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
				t.Error(err)
			}
			executions.Add(1)
			w.WriteHeader(201)
			json.NewEncoder(w).Encode(map[string]string{"token": string(in.Input)})
			return
		}
		out := map[string]string{"3": "6", "7": "28", "0": "0"}[strings.TrimPrefix(r.URL.Path, "/submissions/")]
		var result Result
		result.Status.ID = 3
		result.Stdout = []byte(out)
		json.NewEncoder(w).Encode(result)
	}))
	defer remote.Close()
	client, err := NewClient(remote.URL, "local")
	if err != nil {
		t.Fatal(err)
	}
	client.http = remote.Client()
	worker := Worker{openDB("iiitgsolve_worker"), client, store}
	runCases := func() {
		t.Helper()
		for range pkg.Cases {
			ok, err := worker.Step(context.Background())
			if err != nil || !ok {
				t.Fatal("missing work", err)
			}
		}
	}
	runCases()
	historyPath := "me/history?month=" + month
	before := get("junior", historyPath)
	if before["points"] != float64(100) || before["current_streak"] != float64(1) || before["best_streak"] != float64(1) || get("junior", "practice/"+practice)["state"] != "queued" {
		t.Fatal("ranked priority or streak", before)
	}
	runCases()
	after := get("junior", historyPath)
	health = get("staff", "admin/health")
	if health["queue_alert"] != true || health["queue_p95_ms"].(float64) < 600000 ||
		value("SELECT count(*) FROM judge_queue_wait") != "2" {
		t.Fatal("expected one wait per evaluation, including the delayed practice job", health)
	}
	if get("junior", "practice/"+practice)["state"] != "AC" || executions.Load() != 6 || len(after["attempts"].([]any)) != 2 ||
		after["points"] != before["points"] || after["best_streak"] != before["best_streak"] || after["current_streak"] != before["current_streak"] {
		t.Fatal("practice verdict or scoring", after)
	}
	for _, attempt := range after["attempts"].([]any) {
		if attempt.(map[string]any)["target_id"] == nil {
			t.Fatal("history attempt lacks its problem", attempt)
		}
	}
	if value("SELECT count(*) FROM score_ledger") != "1" || len(get("senior", historyPath)["attempts"].([]any)) != 0 {
		t.Fatal("history isolation")
	}
	exec(`INSERT INTO championship_snapshots(month,division,version,rows,created_by)
 SELECT date_trunc('month',now() AT TIME ZONE 'Asia/Kolkata')::date,'junior',1,jsonb_agg(jsonb_build_object('owner_id',id,'rank',1,'points',100)),(array_agg(id))[1] FROM users WHERE email NOT LIKE 'senior%'`)
	if len(get("junior", "winners")["rows"].([]any)) != 2 {
		t.Fatal("shared winners")
	}
	exec(`INSERT INTO championship_snapshots(month,division,version,rows,created_by)
 SELECT month,division,2,jsonb_build_array(rows->0),created_by FROM championship_snapshots`)
	if len(get("junior", "winners")["rows"].([]any)) != 1 || len(get("senior", "winners")["rows"].([]any)) != 0 {
		t.Fatal("corrected winners or division visibility")
	}

	// Older event dates can cross the IST month boundary. Use the same validated
	// package for a fresh draft on each date, as the scheduler requires.
	exec(`DO $$ DECLARE
        day date; original problem_versions; draft uuid; version uuid; event uuid; receipt uuid; student uuid;
    BEGIN
        SELECT * INTO STRICT original FROM problem_versions;
        SELECT id INTO STRICT student FROM users WHERE email='junior@iiitg.ac.in';
        FOR day IN SELECT (now() AT TIME ZONE 'Asia/Kolkata')::date - n FROM unnest(ARRAY[1,2,4]) AS n LOOP
            INSERT INTO problem_drafts(author_id,statement) VALUES(original.author_id,'earlier day') RETURNING id INTO draft;
            INSERT INTO problem_versions(draft_id,revision,digest,title,division,difficulty,topics,author_id)
            VALUES(draft,1,original.digest,original.title,'junior','easy','{math}',original.author_id) RETURNING id INTO version;
            INSERT INTO problem_validations(version_id,passed,report) VALUES(version,true,'{}');
            INSERT INTO problem_approvals(version_id,author_id,reviewer_id)
            SELECT version,author_id,reviewer_id FROM problem_approvals WHERE version_id=original.id;
            INSERT INTO daily_events(division,local_date,policy_id,opens_at,closes_at,state,published_at)
            SELECT 'junior',day,id,w.opens_at,w.closes_at,'closed',w.opens_at FROM daily_policies
            CROSS JOIN daily_window(day,1440) w WHERE division='junior' RETURNING id INTO event;
            INSERT INTO daily_assignments(event_id,division,draft_id,version_id,method,algorithm,candidate_count)
            VALUES(event,'junior',draft,version,'weighted_random','fixture',1);
            PERFORM monthly_division(student,day::timestamp AT TIME ZONE 'Asia/Kolkata');
            INSERT INTO submission_sources(owner_id,source_code) VALUES(student,'pass') RETURNING id INTO receipt;
            INSERT INTO submissions(id,owner_id,membership_month,event_id,version_id,language,received_at,
                idempotency_key,request_digest,source_sha256)
            VALUES(receipt,student,date_trunc('month',day)::date,event,version,'python',day::timestamp AT TIME ZONE 'Asia/Kolkata',
                gen_random_uuid(),sha256('fixture'),sha256('pass'));
            UPDATE submissions SET state='AC' WHERE id=receipt;
        END LOOP;
    END $$;`)
	streak := get("junior", historyPath)
	if streak["current_streak"] != float64(3) || streak["best_streak"] != float64(3) {
		t.Fatal("consecutive solve dates", streak)
	}
	exec(`UPDATE daily_events SET incident_state='cancelled' WHERE id=$1`, id)
	exec(`SELECT cancel_event_awards($1)`, id)
	streak = get("junior", historyPath)
	if streak["current_streak"] != float64(2) || streak["best_streak"] != float64(2) {
		t.Fatal("streak after cancellation", streak)
	}
	call("junior", "GET", "archive/"+id, "", "", 404)
	call("junior", "POST", "practice", solution, "00000000-0000-4000-8000-000000000003", 404)
}
