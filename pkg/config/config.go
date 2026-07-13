package config

import (
	"os"
	"strconv"
	"time"
)

type Service struct {
	Name string
	Addr string
}

type Gateway struct {
	HTTPAddr string
	Identity string
	Profile  string
	Post     string
	Social   string
	Feed     string
}

type Auth struct {
	JWTSecret       string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
}

type Events struct {
	NATSURL string
}

func Env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func EnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func DefaultAuth() Auth {
	return Auth{
		JWTSecret:       Env("JWT_SECRET", "dev-anonet-secret-change-me"),
		AccessTokenTTL:  time.Duration(EnvInt("ACCESS_TTL_MIN", 60)) * time.Minute,
		RefreshTokenTTL: time.Duration(EnvInt("REFRESH_TTL_H", 720)) * time.Hour,
	}
}

func DefaultGateway() Gateway {
	return Gateway{
		HTTPAddr: Env("GATEWAY_HTTP_ADDR", ":8080"),
		Identity: Env("IDENTITY_GRPC_ADDR", "127.0.0.1:9001"),
		Profile:  Env("PROFILE_GRPC_ADDR", "127.0.0.1:9002"),
		Post:     Env("POST_GRPC_ADDR", "127.0.0.1:9003"),
		Social:   Env("SOCIAL_GRPC_ADDR", "127.0.0.1:9004"),
		Feed:     Env("FEED_GRPC_ADDR", "127.0.0.1:9005"),
	}
}

func DefaultEvents() Events {
	return Events{NATSURL: Env("NATS_URL", "nats://127.0.0.1:4222")}
}
