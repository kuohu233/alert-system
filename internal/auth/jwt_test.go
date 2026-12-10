package auth

import (
	"strings"
	"testing"
	"time"
)

func TestGenerateAndParse(t *testing.T) {
	tm := NewTokenManager("test-secret", time.Hour)

	token, err := tm.Generate("admin")
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	claims, err := tm.Parse(token)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if claims.Username != "admin" {
		t.Errorf("username = %q, want admin", claims.Username)
	}
}

func TestParseExpiredToken(t *testing.T) {
	tm := NewTokenManager("test-secret", -time.Minute) // 签发即过期

	token, err := tm.Generate("admin")
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if _, err := tm.Parse(token); err == nil {
		t.Error("expected error for expired token")
	}
}

func TestParseTamperedToken(t *testing.T) {
	tm := NewTokenManager("test-secret", time.Hour)
	token, _ := tm.Generate("admin")

	tampered := token[:len(token)-3] + "abc"
	if _, err := tm.Parse(tampered); err == nil {
		t.Error("expected error for tampered signature")
	}
}

func TestParseWrongSecret(t *testing.T) {
	token, _ := NewTokenManager("secret-a", time.Hour).Generate("admin")

	if _, err := NewTokenManager("secret-b", time.Hour).Parse(token); err == nil {
		t.Error("expected error when secret differs")
	}
}

func TestParseGarbage(t *testing.T) {
	tm := NewTokenManager("test-secret", time.Hour)
	for _, s := range []string{"", "abc", strings.Repeat("a.", 2)} {
		if _, err := tm.Parse(s); err == nil {
			t.Errorf("expected error for %q", s)
		}
	}
}
