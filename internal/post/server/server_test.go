package server_test

import (
	"context"
	"testing"
	"time"

	postv1 "anonet/gen/post/v1"
	"anonet/internal/post/server"
	"anonet/internal/post/store"
)

func TestCreateLikeUnlike(t *testing.T) {
	svc := server.New(store.NewMemory(), nil)
	ctx := context.Background()

	post, err := svc.Create(ctx, &postv1.CreatePostRequest{AuthorId: "a1", Body: "hello anon"})
	if err != nil {
		t.Fatal(err)
	}
	like, err := svc.Like(ctx, &postv1.LikeRequest{PostId: post.GetId(), IdentityId: "b1"})
	if err != nil || like.GetLikeCount() != 1 {
		t.Fatalf("like: %+v err=%v", like, err)
	}
	unlike, err := svc.Unlike(ctx, &postv1.UnlikeRequest{PostId: post.GetId(), IdentityId: "b1"})
	if err != nil || unlike.GetLikeCount() != 0 {
		t.Fatalf("unlike: %+v err=%v", unlike, err)
	}
	_ = time.Now()
}
