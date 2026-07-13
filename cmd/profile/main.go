package main

import (
	"log/slog"
	"os"

	profilev1 "anonet/gen/profile/v1"
	"anonet/internal/profile/server"
	"anonet/internal/profile/store"
	"anonet/pkg/config"
	"anonet/pkg/grpcutil"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	addr := config.Env("PROFILE_LISTEN_ADDR", ":9002")
	svc := server.New(store.NewMemory())

	srv := grpcutil.NewServer()
	profilev1.RegisterProfileServiceServer(srv, svc)

	if err := grpcutil.Serve(addr, srv, "profile"); err != nil {
		slog.Error("profile stopped", "err", err)
		os.Exit(1)
	}
}
