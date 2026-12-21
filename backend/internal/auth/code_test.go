package auth

import (
	"crypto/hmac"
	"errors"
	"strings"
	"testing"
)

func TestEmailValidation(t *testing.T) {
	for _, tc := range []struct {
		name string
		raw  string
		want string
	}{
		{"valid lowercase", "student@iiitg.ac.in", "student@iiitg.ac.in"},
		{"normalizes case and spaces", "  Student.Name@IIITG.AC.IN \t", "student.name@iiitg.ac.in"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Email(tc.raw)
			if err != nil || got != tc.want {
				t.Fatalf("Email(%q) = (%q, %v), want (%q, nil)", tc.raw, got, err, tc.want)
			}
		})
	}

	tooLong := strings.Repeat("a", 243) + "@iiitg.ac.in" // 255 bytes
	for _, tc := range []struct {
		name string
		raw  string
	}{
		{"empty", ""},
		{"external domain", "student@gmail.com"},
		{"subdomain suffix", "student@evil.iiitg.ac.in"},
		{"prefix lookalike", "student@evil-iiitg.ac.in"},
		{"trailing domain", "student@iiitg.ac.in.evil.com"},
		{"display name", "Student <student@iiitg.ac.in>"},
		{"missing local part", "@iiitg.ac.in"},
		{"exceeds max length", tooLong},
	} {
		t.Run("rejects "+tc.name, func(t *testing.T) {
			got, err := Email(tc.raw)
			if !errors.Is(err, ErrDenied) || got != "" {
				t.Fatalf("Email(%q) = (%q, %v), want (\"\", ErrDenied)", tc.raw, got, err)
			}
		})
	}
}

func TestCodeDigestBoundToBrowser(t *testing.T) {
	a := codeDigest("browser-a", "12345678")
	aRepeat := codeDigest("browser-a", "12345678")
	b := codeDigest("browser-b", "12345678")
	differentCode := codeDigest("browser-a", "87654321")

	if !hmac.Equal(a, aRepeat) {
		t.Fatal("expected identical digest for same browser and code")
	}
	if hmac.Equal(a, b) {
		t.Fatal("digest must differ across browsers")
	}
	if hmac.Equal(a, differentCode) {
		t.Fatal("digest must differ across codes")
	}
}
