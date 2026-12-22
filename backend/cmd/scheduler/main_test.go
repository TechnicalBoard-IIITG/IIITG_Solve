package main

import "testing"

func TestLoadRetentionConfig(t *testing.T) {
	envMap := func(m map[string]string) func(string) string {
		return func(k string) string { return m[k] }
	}

	t.Run("disabled when REPLAY_RETENTION_DAYS unset", func(t *testing.T) {
		days, store, err := loadRetentionConfig(envMap(nil))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if days != 0 || store != nil {
			t.Fatalf("got (%d, %v), want (0, nil)", days, store)
		}
	})

	t.Run("rejects out-of-range or non-integer days", func(t *testing.T) {
		for _, raw := range []string{"0", "-1", "3651", "thirty"} {
			t.Run(raw, func(t *testing.T) {
				if _, _, err := loadRetentionConfig(envMap(map[string]string{"REPLAY_RETENTION_DAYS": raw})); err == nil {
					t.Fatalf("expected error for REPLAY_RETENTION_DAYS=%q", raw)
				}
			})
		}
	})

	t.Run("rejects invalid storage endpoint when enabled", func(t *testing.T) {
		if _, _, err := loadRetentionConfig(envMap(map[string]string{
			"REPLAY_RETENTION_DAYS": "30",
			"S3_ENDPOINT":           "http://bad-scheme-with-path/foo",
			"S3_BUCKET":             "bucket",
		})); err == nil {
			t.Fatal("expected error for invalid S3 endpoint")
		}
	})

	t.Run("returns days and store for valid config", func(t *testing.T) {
		days, store, err := loadRetentionConfig(envMap(map[string]string{
			"REPLAY_RETENTION_DAYS": "30",
			"S3_ENDPOINT":           "storage.internal:9000",
			"S3_BUCKET":             "iiitgsolve-private",
			"S3_ACCESS_KEY":         "key",
			"S3_SECRET_KEY":         "secret",
			"S3_LOCAL_HTTP":         "true",
		}))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if days != 30 || store == nil {
			t.Fatalf("got (%d, %v), want (30, non-nil)", days, store)
		}
	})
}
