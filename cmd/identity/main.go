package main

import (
	"log/slog"
	"os"

	identityv1 "anonet/gen/identity/v1"
	"anonet/internal/identity/server"
	"anonet/internal/identity/store"
	"anonet/pkg/auth"
	"anonet/pkg/config"
	"anonet/pkg/grpcutil"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	addr := config.Env("IDENTITY_LISTEN_ADDR", ":9001")
	tokens := auth.NewManager(config.DefaultAuth())
	svc := server.New(store.NewMemory(), tokens)

	srv := grpcutil.NewServer()
	identityv1.RegisterIdentityServiceServer(srv, svc)

	if err := grpcutil.Serve(addr, srv, "identity"); err != nil {
		slog.Error("identity stopped", "err", err)
		os.Exit(1)
	}
}
