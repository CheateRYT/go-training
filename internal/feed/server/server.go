package server

import (
	"context"
	"time"

	feedv1 "anonet/gen/feed/v1"
	socialv1 "anonet/gen/social/v1"
	"anonet/internal/feed/store"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	feedv1.UnimplementedFeedServiceServer
	store  store.Store
	social socialv1.SocialServiceClient
}

func New(st store.Store, social socialv1.SocialServiceClient) *Server {
	return &Server{store: st, social: social}
}

func (s *Server) Home(ctx context.Context, req *feedv1.HomeFeedRequest) (*feedv1.FeedResponse, error) {
	if req.GetIdentityId() == "" {
		return nil, status.Error(codes.InvalidArgument, "identity_id required")
	}
	edges, err := s.social.ListFollowing(ctx, &socialv1.ListEdgesRequest{
		IdentityId: req.GetIdentityId(),
		Limit:      500,
	})
	if err != nil {
		return nil, status.Errorf(codes.Unavailable, "social: %v", err)
	}
	authors := append([]string{req.GetIdentityId()}, edges.GetIdentityIds()...)
	items, next, err := s.store.Home(ctx, authors, int(req.GetLimit()), req.GetCursor())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "home: %v", err)
	}
	return toResp(items, next), nil
}

func (s *Server) Discover(ctx context.Context, req *feedv1.DiscoverRequest) (*feedv1.FeedResponse, error) {
	items, next, err := s.store.Discover(ctx, int(req.GetLimit()), req.GetCursor())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "discover: %v", err)
	}
	return toResp(items, next), nil
}

func (s *Server) IngestPost(ctx context.Context, req *feedv1.IngestPostRequest) (*feedv1.IngestPostResponse, error) {
	if req.GetPostId() == "" || req.GetAuthorId() == "" {
		return nil, status.Error(codes.InvalidArgument, "post_id and author_id required")
	}
	ts := time.Unix(req.GetCreatedAtUnix(), 0).UTC()
	if req.GetCreatedAtUnix() == 0 {
		ts = time.Now().UTC()
	}
	if err := s.store.Ingest(ctx, store.Item{
		PostID:    req.GetPostId(),
		AuthorID:  req.GetAuthorId(),
		CreatedAt: ts,
	}); err != nil {
		return nil, status.Errorf(codes.Internal, "ingest: %v", err)
	}
	return &feedv1.IngestPostResponse{Ok: true}, nil
}

func toResp(items []store.Item, next string) *feedv1.FeedResponse {
	out := make([]*feedv1.FeedItem, 0, len(items))
	for _, it := range items {
		out = append(out, &feedv1.FeedItem{
			PostId:        it.PostID,
			AuthorId:      it.AuthorID,
			CreatedAtUnix: it.CreatedAt.Unix(),
		})
	}
	return &feedv1.FeedResponse{Items: out, NextCursor: next}
}
