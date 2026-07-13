package auth_test

import (
	"testing"
	"time"

	"anonet/pkg/auth"
	"anonet/pkg/config"
)

func TestIssueAndParse(t *testing.T) {
	m := auth.NewManager(config.Auth{
		JWTSecret:       "test-secret",
		AccessTokenTTL:  time.Minute,
		RefreshTokenTTL: time.Hour,
	})
	pair, err := m.Issue("user-1")
	if err != nil {
		t.Fatal(err)
	}
	id, err := m.ParseAccess(pair.AccessToken)
	if err != nil || id != "user-1" {
		t.Fatalf("access parse: id=%s err=%v", id, err)
	}
	id, err = m.ParseRefresh(pair.RefreshToken)
	if err != nil || id != "user-1" {
		t.Fatalf("refresh parse: id=%s err=%v", id, err)
	}
}

func TestRecoveryCodeRoundtrip(t *testing.T) {
	plain, hash, err := auth.NewRecoveryCode()
	if err != nil {
		t.Fatal(err)
	}
	if plain == "" || hash == "" {
		t.Fatal("empty recovery material")
	}
	if auth.HashRecoveryCode(plain) != hash {
		t.Fatal("hash mismatch")
	}
}
