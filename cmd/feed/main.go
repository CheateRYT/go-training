package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	feedv1 "anonet/gen/feed/v1"
	socialv1 "anonet/gen/social/v1"
	"anonet/internal/feed/server"
	"anonet/internal/feed/store"
	"anonet/pkg/config"
	"anonet/pkg/events"
	"anonet/pkg/grpcutil"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	addr := config.Env("FEED_LISTEN_ADDR", ":9005")
	socialAddr := config.Env("SOCIAL_GRPC_ADDR", "127.0.0.1:9004")

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	socialConn, err := grpcutil.Dial(ctx, socialAddr)
	if err != nil {
		slog.Error("dial social", "err", err)
		os.Exit(1)
	}
	defer socialConn.Close()

	mem := store.NewMemory()
	svc := server.New(mem, socialv1.NewSocialServiceClient(socialConn))

	bus := events.ConnectOptional(config.DefaultEvents().NATSURL)
	defer bus.Close()
	if err := bus.SubscribePostCreated(func(ev events.PostCreated) {
		_, err := svc.IngestPost(context.Background(), &feedv1.IngestPostRequest{
			PostId:        ev.PostID,
			AuthorId:      ev.AuthorID,
			CreatedAtUnix: ev.CreatedAtUnix,
		})
		if err != nil {
			slog.Error("ingest from event failed", "err", err, "post_id", ev.PostID)
		}
	}); err != nil {
		slog.Error("subscribe post.created", "err", err)
	}

	srv := grpcutil.NewServer()
	feedv1.RegisterFeedServiceServer(srv, svc)

	if err := grpcutil.Serve(addr, srv, "feed"); err != nil {
		slog.Error("feed stopped", "err", err)
		os.Exit(1)
	}
}
