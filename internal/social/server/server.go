package server

import (
	"context"
	"errors"

	socialv1 "anonet/gen/social/v1"
	"anonet/internal/social/store"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	socialv1.UnimplementedSocialServiceServer
	store store.Store
}

func New(st store.Store) *Server {
	return &Server{store: st}
}

func (s *Server) Follow(ctx context.Context, req *socialv1.FollowRequest) (*socialv1.FollowResponse, error) {
	if req.GetFollowerId() == "" || req.GetFolloweeId() == "" {
		return nil, status.Error(codes.InvalidArgument, "follower_id and followee_id required")
	}
	if err := s.store.Follow(ctx, req.GetFollowerId(), req.GetFolloweeId()); err != nil {
		if errors.Is(err, store.ErrSelfFollow) {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, status.Errorf(codes.Internal, "follow: %v", err)
	}
	return &socialv1.FollowResponse{Ok: true}, nil
}

func (s *Server) Unfollow(ctx context.Context, req *socialv1.UnfollowRequest) (*socialv1.UnfollowResponse, error) {
	if err := s.store.Unfollow(ctx, req.GetFollowerId(), req.GetFolloweeId()); err != nil {
		return nil, status.Errorf(codes.Internal, "unfollow: %v", err)
	}
	return &socialv1.UnfollowResponse{Ok: true}, nil
}

func (s *Server) ListFollowing(ctx context.Context, req *socialv1.ListEdgesRequest) (*socialv1.ListEdgesResponse, error) {
	ids, next, err := s.store.ListFollowing(ctx, req.GetIdentityId(), int(req.GetLimit()), req.GetCursor())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list following: %v", err)
	}
	return &socialv1.ListEdgesResponse{IdentityIds: ids, NextCursor: next}, nil
}

func (s *Server) ListFollowers(ctx context.Context, req *socialv1.ListEdgesRequest) (*socialv1.ListEdgesResponse, error) {
	ids, next, err := s.store.ListFollowers(ctx, req.GetIdentityId(), int(req.GetLimit()), req.GetCursor())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list followers: %v", err)
	}
	return &socialv1.ListEdgesResponse{IdentityIds: ids, NextCursor: next}, nil
}

func (s *Server) IsFollowing(ctx context.Context, req *socialv1.IsFollowingRequest) (*socialv1.IsFollowingResponse, error) {
	return &socialv1.IsFollowingResponse{
		Following: s.store.IsFollowing(ctx, req.GetFollowerId(), req.GetFolloweeId()),
	}, nil
}
