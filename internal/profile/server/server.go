package server

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	profilev1 "anonet/gen/profile/v1"
	"anonet/internal/profile/store"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	profilev1.UnimplementedProfileServiceServer
	store store.Store
}

func New(st store.Store) *Server {
	return &Server{store: st}
}

func (s *Server) Upsert(ctx context.Context, req *profilev1.UpsertProfileRequest) (*profilev1.Profile, error) {
	if req.GetIdentityId() == "" {
		return nil, status.Error(codes.InvalidArgument, "identity_id required")
	}
	nick := strings.TrimSpace(req.GetNickname())
	if nick == "" {
		return nil, status.Error(codes.InvalidArgument, "nickname required")
	}
	if utf8.RuneCountInString(nick) > 32 {
		return nil, status.Error(codes.InvalidArgument, "nickname too long")
	}
	if utf8.RuneCountInString(req.GetBio()) > 280 {
		return nil, status.Error(codes.InvalidArgument, "bio too long")
	}

	p, err := s.store.Upsert(ctx, store.Profile{
		IdentityID: req.GetIdentityId(),
		Nickname:   nick,
		Bio:        strings.TrimSpace(req.GetBio()),
		AvatarURL:  strings.TrimSpace(req.GetAvatarUrl()),
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "upsert: %v", err)
	}
	return toProto(p), nil
}

func (s *Server) Get(ctx context.Context, req *profilev1.GetProfileRequest) (*profilev1.Profile, error) {
	p, err := s.store.Get(ctx, req.GetIdentityId())
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "profile not found")
		}
		return nil, status.Errorf(codes.Internal, "get: %v", err)
	}
	return toProto(p), nil
}

func (s *Server) GetBatch(ctx context.Context, req *profilev1.GetBatchRequest) (*profilev1.GetBatchResponse, error) {
	list, err := s.store.GetBatch(ctx, req.GetIdentityIds())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "batch: %v", err)
	}
	out := make([]*profilev1.Profile, 0, len(list))
	for _, p := range list {
		out = append(out, toProto(p))
	}
	return &profilev1.GetBatchResponse{Profiles: out}, nil
}

func toProto(p store.Profile) *profilev1.Profile {
	return &profilev1.Profile{
		IdentityId:    p.IdentityID,
		Nickname:      p.Nickname,
		Bio:           p.Bio,
		AvatarUrl:     p.AvatarURL,
		CreatedAtUnix: p.CreatedAt.Unix(),
		UpdatedAtUnix: p.UpdatedAt.Unix(),
	}
}
