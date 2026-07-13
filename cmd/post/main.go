package main

import (
	"log/slog"
	"os"

	postv1 "anonet/gen/post/v1"
	"anonet/internal/post/server"
	"anonet/internal/post/store"
	"anonet/pkg/config"
	"anonet/pkg/events"
	"anonet/pkg/grpcutil"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	addr := config.Env("POST_LISTEN_ADDR", ":9003")
	bus := events.ConnectOptional(config.DefaultEvents().NATSURL)
	defer bus.Close()

	svc := server.New(store.NewMemory(), bus)
	srv := grpcutil.NewServer()
	postv1.RegisterPostServiceServer(srv, svc)

	if err := grpcutil.Serve(addr, srv, "post"); err != nil {
		slog.Error("post stopped", "err", err)
		os.Exit(1)
	}
}
