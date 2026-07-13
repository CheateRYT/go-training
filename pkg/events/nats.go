package events

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/nats-io/nats.go"
)

const (
	SubjectPostCreated = "anonet.post.created"
)

type PostCreated struct {
	PostID        string `json:"post_id"`
	AuthorID      string `json:"author_id"`
	CreatedAtUnix int64  `json:"created_at_unix"`
}

type Bus struct {
	nc *nats.Conn
}

func Connect(url string) (*Bus, error) {
	nc, err := nats.Connect(url,
		nats.Name("anonet"),
		nats.Timeout(3*time.Second),
		nats.MaxReconnects(-1),
		nats.ReconnectWait(time.Second),
	)
	if err != nil {
		return nil, fmt.Errorf("nats connect: %w", err)
	}
	slog.Info("connected to NATS", "url", url)
	return &Bus{nc: nc}, nil
}

// ConnectOptional returns a nil bus (no-op publish/subscribe) when NATS is unavailable.
func ConnectOptional(url string) *Bus {
	bus, err := Connect(url)
	if err != nil {
		slog.Warn("NATS unavailable; running without event bus", "err", err)
		return nil
	}
	return bus
}

func (b *Bus) Close() {
	if b == nil || b.nc == nil {
		return
	}
	b.nc.Close()
}

func (b *Bus) PublishPostCreated(ctx context.Context, ev PostCreated) error {
	if b == nil || b.nc == nil {
		return nil
	}
	_ = ctx
	data, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	return b.nc.Publish(SubjectPostCreated, data)
}

func (b *Bus) SubscribePostCreated(handler func(PostCreated)) error {
	if b == nil || b.nc == nil {
		return nil
	}
	_, err := b.nc.Subscribe(SubjectPostCreated, func(msg *nats.Msg) {
		var ev PostCreated
		if err := json.Unmarshal(msg.Data, &ev); err != nil {
			slog.Error("bad post.created payload", "err", err)
			return
		}
		handler(ev)
	})
	return err
}
