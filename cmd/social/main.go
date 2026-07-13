package main

import (
	"log/slog"
	"os"

	socialv1 "anonet/gen/social/v1"
	"anonet/internal/social/server"
	"anonet/internal/social/store"
	"anonet/pkg/config"
	"anonet/pkg/grpcutil"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	addr := config.Env("SOCIAL_LISTEN_ADDR", ":9004")
	svc := server.New(store.NewMemory())

	srv := grpcutil.NewServer()
	socialv1.RegisterSocialServiceServer(srv, svc)

	if err := grpcutil.Serve(addr, srv, "social"); err != nil {
		slog.Error("social stopped", "err", err)
		os.Exit(1)
	}
}
