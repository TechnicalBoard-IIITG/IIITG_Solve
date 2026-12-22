package access

import (
	"bytes"
	"strings"
	"testing"
)

func TestSubmissionInputValid(t *testing.T) {
	const validUUID = "123e4567-e89b-12d3-a456-426614174000"

	cases := []struct {
		name string
		in   submissionInput
		want bool
	}{
		{
			name: "valid cpp",
			in:   submissionInput{EventID: validUUID, Language: "cpp", Source: "int main() {}"},
			want: true,
		},
		{
			name: "valid python",
			in:   submissionInput{EventID: validUUID, Language: "python", Source: "print(1)"},
			want: true,
		},
		{
			name: "invalid uuid event_id",
			in:   submissionInput{EventID: "not-a-uuid", Language: "cpp", Source: "int main() {}"},
			want: false,
		},
		{
			name: "unsupported language go",
			in:   submissionInput{EventID: validUUID, Language: "go", Source: "package main"},
			want: false,
		},
		{
			name: "unsupported language uppercase CPP",
			in:   submissionInput{EventID: validUUID, Language: "CPP", Source: "int main() {}"},
			want: false,
		},
		{
			name: "empty source",
			in:   submissionInput{EventID: validUUID, Language: "python", Source: ""},
			want: false,
		},
		{
			name: "whitespace-only source",
			in:   submissionInput{EventID: validUUID, Language: "python", Source: " \t\n\r "},
			want: false,
		},
		{
			name: "source with NUL byte",
			in:   submissionInput{EventID: validUUID, Language: "python", Source: "print(1)\x00"},
			want: false,
		},
		{
			name: "exact 65536-byte source",
			in:   submissionInput{EventID: validUUID, Language: "cpp", Source: strings.Repeat("a", 65536)},
			want: true,
		},
		{
			name: "65537-byte source",
			in:   submissionInput{EventID: validUUID, Language: "cpp", Source: strings.Repeat("a", 65537)},
			want: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.in.valid(); got != tc.want {
				t.Fatalf("valid() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestSubmissionInputDigest(t *testing.T) {
	const (
		eventA   = "123e4567-e89b-12d3-a456-426614174000"
		eventB   = "123e4567-e89b-12d3-a456-426614174001"
		sessionL = "abcdef01-2345-6789-abcd-ef0123456789"
		sessionU = "ABCDEF01-2345-6789-ABCD-EF0123456789"
		sessionB = "abcdef01-2345-6789-abcd-ef0123456780"
	)

	base := submissionInput{
		EventID:  eventA,
		Language: "python",
		Source:   "print(1)",
	}
	baseDigest := base.digest()

	if !bytes.Equal(baseDigest, base.digest()) {
		t.Fatal("digest() is not deterministic across repeated calls")
	}

	withReplay := base
	withReplay.Replay = &replayLink{Session: sessionL, Ack: 5}
	replayDigest := withReplay.digest()

	if bytes.Equal(baseDigest, replayDigest) {
		t.Fatal("nil vs non-nil Replay should produce different digests")
	}

	diffCases := []struct {
		name string
		a, b []byte
	}{
		{
			name: "EventID change",
			a:    baseDigest,
			b:    submissionInput{EventID: eventB, Language: base.Language, Source: base.Source}.digest(),
		},
		{
			name: "Language change",
			a:    baseDigest,
			b:    submissionInput{EventID: base.EventID, Language: "cpp", Source: base.Source}.digest(),
		},
		{
			name: "Source change",
			a:    baseDigest,
			b:    submissionInput{EventID: base.EventID, Language: base.Language, Source: "print(2)"}.digest(),
		},
		{
			name: "Replay.Session change",
			a:    replayDigest,
			b:    submissionInput{EventID: base.EventID, Language: base.Language, Source: base.Source, Replay: &replayLink{Session: sessionB, Ack: 5}}.digest(),
		},
		{
			name: "Replay.Ack change",
			a:    replayDigest,
			b:    submissionInput{EventID: base.EventID, Language: base.Language, Source: base.Source, Replay: &replayLink{Session: sessionL, Ack: 6}}.digest(),
		},
	}

	for _, tc := range diffCases {
		t.Run(tc.name, func(t *testing.T) {
			if bytes.Equal(tc.a, tc.b) {
				t.Fatalf("expected different digests for %s", tc.name)
			}
		})
	}

	upperReplay := submissionInput{
		EventID:  base.EventID,
		Language: base.Language,
		Source:   base.Source,
		Replay:   &replayLink{Session: sessionU, Ack: 5},
	}
	if !bytes.Equal(replayDigest, upperReplay.digest()) {
		t.Fatal("Replay.Session upper vs lower UUID should produce identical digest")
	}
}
