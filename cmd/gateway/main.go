package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	feedv1 "anonet/gen/feed/v1"
	identityv1 "anonet/gen/identity/v1"
	postv1 "anonet/gen/post/v1"
	profilev1 "anonet/gen/profile/v1"
	socialv1 "anonet/gen/social/v1"
	"anonet/internal/gateway/handler"
	"anonet/internal/gateway/middleware"
	"anonet/pkg/config"
	"anonet/pkg/grpcutil"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))
	cfg := config.DefaultGateway()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	identityConn := mustDial(ctx, cfg.Identity)
	profileConn := mustDial(ctx, cfg.Profile)
	postConn := mustDial(ctx, cfg.Post)
	socialConn := mustDial(ctx, cfg.Social)
	feedConn := mustDial(ctx, cfg.Feed)
	defer identityConn.Close()
	defer profileConn.Close()
	defer postConn.Close()
	defer socialConn.Close()
	defer feedConn.Close()

	identityClient := identityv1.NewIdentityServiceClient(identityConn)
	api := &handler.API{
		Identity: identityClient,
		Profile:  profilev1.NewProfileServiceClient(profileConn),
		Post:     postv1.NewPostServiceClient(postConn),
		Social:   socialv1.NewSocialServiceClient(socialConn),
		Feed:     feedv1.NewFeedServiceClient(feedConn),
	}

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery(), requestLog())

	authMW := middleware.Auth(func(accessToken string) (string, bool) {
		resp, err := identityClient.ValidateToken(context.Background(), &identityv1.ValidateTokenRequest{
			AccessToken: accessToken,
		})
		if err != nil || !resp.GetValid() {
			return "", false
		}
		return resp.GetIdentityId(), true
	})
	api.Register(r, authMW)

	srv := &http.Server{Addr: cfg.HTTPAddr, Handler: r}
	go func() {
		slog.Info("gateway listening", "addr", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("gateway failed", "err", err)
			os.Exit(1)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	_ = srv.Shutdown(shutdownCtx)
}

func mustDial(ctx context.Context, addr string) *grpc.ClientConn {
	conn, err := grpcutil.Dial(ctx, addr)
	if err != nil {
		slog.Error("dial failed", "addr", addr, "err", err)
		os.Exit(1)
	}
	return conn
}

func requestLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		slog.Info("http",
			"method", c.Request.Method,
			"path", c.FullPath(),
			"status", c.Writer.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
		)
	}
}
