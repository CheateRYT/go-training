package server

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	postv1 "anonet/gen/post/v1"
	"anonet/internal/post/store"
	"anonet/pkg/events"
	"anonet/pkg/ids"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	postv1.UnimplementedPostServiceServer
	store store.Store
	bus   *events.Bus
}

func New(st store.Store, bus *events.Bus) *Server {
	return &Server{store: st, bus: bus}
}

func (s *Server) Create(ctx context.Context, req *postv1.CreatePostRequest) (*postv1.Post, error) {
	body := strings.TrimSpace(req.GetBody())
	if req.GetAuthorId() == "" {
		return nil, status.Error(codes.InvalidArgument, "author_id required")
	}
	if body == "" {
		return nil, status.Error(codes.InvalidArgument, "body required")
	}
	if utf8.RuneCountInString(body) > 2000 {
		return nil, status.Error(codes.InvalidArgument, "body too long")
	}

	p, err := s.store.Create(ctx, store.Post{
		ID:       ids.New(),
		AuthorID: req.GetAuthorId(),
		Body:     body,
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "create: %v", err)
	}

	_ = s.bus.PublishPostCreated(ctx, events.PostCreated{
		PostID:        p.ID,
		AuthorID:      p.AuthorID,
		CreatedAtUnix: p.CreatedAt.Unix(),
	})

	return s.toProto(ctx, p, req.GetAuthorId()), nil
}

func (s *Server) Get(ctx context.Context, req *postv1.GetPostRequest) (*postv1.Post, error) {
	p, err := s.store.Get(ctx, req.GetId())
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "post not found")
		}
		return nil, status.Errorf(codes.Internal, "get: %v", err)
	}
	return s.toProto(ctx, p, req.GetViewerId()), nil
}

func (s *Server) Delete(ctx context.Context, req *postv1.DeletePostRequest) (*postv1.DeletePostResponse, error) {
	err := s.store.Delete(ctx, req.GetId(), req.GetRequesterId())
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "post not found")
		}
		if errors.Is(err, store.ErrForbidden) {
			return nil, status.Error(codes.PermissionDenied, "not author")
		}
		return nil, status.Errorf(codes.Internal, "delete: %v", err)
	}
	return &postv1.DeletePostResponse{Deleted: true}, nil
}

func (s *Server) ListByAuthor(ctx context.Context, req *postv1.ListByAuthorRequest) (*postv1.ListPostsResponse, error) {
	list, next, err := s.store.ListByAuthor(ctx, req.GetAuthorId(), int(req.GetLimit()), req.GetCursor())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list: %v", err)
	}
	out := make([]*postv1.Post, 0, len(list))
	for _, p := range list {
		out = append(out, s.toProto(ctx, p, req.GetViewerId()))
	}
	return &postv1.ListPostsResponse{Posts: out, NextCursor: next}, nil
}

func (s *Server) GetBatch(ctx context.Context, req *postv1.GetBatchRequest) (*postv1.ListPostsResponse, error) {
	list, err := s.store.GetBatch(ctx, req.GetIds())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "batch: %v", err)
	}
	out := make([]*postv1.Post, 0, len(list))
	for _, p := range list {
		out = append(out, s.toProto(ctx, p, req.GetViewerId()))
	}
	return &postv1.ListPostsResponse{Posts: out}, nil
}

func (s *Server) Like(ctx context.Context, req *postv1.LikeRequest) (*postv1.LikeResponse, error) {
	n, err := s.store.Like(ctx, req.GetPostId(), req.GetIdentityId())
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "post not found")
		}
		return nil, status.Errorf(codes.Internal, "like: %v", err)
	}
	return &postv1.LikeResponse{LikeCount: n}, nil
}

func (s *Server) Unlike(ctx context.Context, req *postv1.UnlikeRequest) (*postv1.UnlikeResponse, error) {
	n, err := s.store.Unlike(ctx, req.GetPostId(), req.GetIdentityId())
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "post not found")
		}
		return nil, status.Errorf(codes.Internal, "unlike: %v", err)
	}
	return &postv1.UnlikeResponse{LikeCount: n}, nil
}

func (s *Server) toProto(ctx context.Context, p store.Post, viewerID string) *postv1.Post {
	return &postv1.Post{
		Id:            p.ID,
		AuthorId:      p.AuthorID,
		Body:          p.Body,
		LikeCount:     s.store.LikeCount(ctx, p.ID),
		CreatedAtUnix: p.CreatedAt.Unix(),
		LikedByViewer: viewerID != "" && s.store.LikedBy(ctx, p.ID, viewerID),
	}
}
