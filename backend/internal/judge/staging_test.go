package judge

import (
	"context"
	"iiitgsolve/backend/internal/problems"
	"os"
	"testing"
	"time"
)

// Opt in only on the application side of an isolated deployment.
func TestLiveJudge(t *testing.T) {
	if os.Getenv("TEST_LIVE_JUDGE") != "true" {
		t.Skip("requires private staging judge")
	}
	c, err := NewClient(os.Getenv("JUDGE0_URL"), os.Getenv("JUDGE0_TOKEN"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		id     int
		source string
		want   string
	}{
		{"Python", 71, "print(int(input())+1)", "AC"},
		{"C++", 54, "#include <iostream>\nint main(){int n;std::cin>>n;std::cout<<n+1;}", "AC"},
		{"timeout", 71, "while True: pass", "TLE"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			token, err := c.create(ctx, caseRequest{LanguageID: tc.id, Source: []byte(tc.source), Input: []byte("41"), CPU: 1, Wall: 4, Memory: 131072, Stack: 8192, Processes: 32, File: 2})
			if err != nil {
				t.Fatal(err)
			}
			for {
				r, err := c.poll(ctx, token)
				if err != nil {
					t.Fatal(err)
				}
				if r.Status.ID != 1 && r.Status.ID != 2 {
					if got := verdict(r, "42", problems.Limits{OutputBytes: 1024, MemoryMiB: 128}); got != tc.want {
						t.Fatalf("got %s, want %s", got, tc.want)
					}
					return
				}
				select {
				case <-ctx.Done():
					t.Fatal("judge did not finish")
				case <-time.After(time.Second):
				}
			}
		})
	}
}
