package server_test

import (
	"context"
	"testing"
	"time"

	identityv1 "anonet/gen/identity/v1"
	"anonet/internal/identity/server"
	"anonet/internal/identity/store"
	"anonet/pkg/auth"
	"anonet/pkg/config"
)

func TestAnonymousLifecycle(t *testing.T) {
	svc := server.New(store.NewMemory(), auth.NewManager(config.Auth{
		JWTSecret:       "test",
		AccessTokenTTL:  time.Minute,
		RefreshTokenTTL: time.Hour,
	}))
	ctx := context.Background()

	created, err := svc.CreateAnonymous(ctx, &identityv1.CreateAnonymousRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if created.GetIdentityId() == "" || created.GetRecoveryCode() == "" {
		t.Fatal("missing identity or recovery code")
	}

	valid, err := svc.ValidateToken(ctx, &identityv1.ValidateTokenRequest{AccessToken: created.GetAccessToken()})
	if err != nil || !valid.GetValid() || valid.GetIdentityId() != created.GetIdentityId() {
		t.Fatalf("validate: %+v err=%v", valid, err)
	}

	recovered, err := svc.Recover(ctx, &identityv1.RecoverRequest{RecoveryCode: created.GetRecoveryCode()})
	if err != nil {
		t.Fatal(err)
	}
	if recovered.GetIdentityId() != created.GetIdentityId() {
		t.Fatal("identity changed on recover")
	}
	// old recovery code must stop working
	_, err = svc.Recover(ctx, &identityv1.RecoverRequest{RecoveryCode: created.GetRecoveryCode()})
	if err == nil {
		t.Fatal("expected old recovery code to fail")
	}
}
