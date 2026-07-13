package server

import (
	"context"
	"errors"

	identityv1 "anonet/gen/identity/v1"
	"anonet/internal/identity/store"
	"anonet/pkg/auth"
	"anonet/pkg/ids"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	identityv1.UnimplementedIdentityServiceServer
	store  store.Store
	tokens *auth.Manager
}

func New(st store.Store, tokens *auth.Manager) *Server {
	return &Server{store: st, tokens: tokens}
}

func (s *Server) CreateAnonymous(ctx context.Context, _ *identityv1.CreateAnonymousRequest) (*identityv1.CreateAnonymousResponse, error) {
	plain, hash, err := auth.NewRecoveryCode()
	if err != nil {
		return nil, status.Errorf(codes.Internal, "recovery code: %v", err)
	}
	id := ids.New()
	if _, err := s.store.Create(ctx, id, hash); err != nil {
		return nil, status.Errorf(codes.Internal, "create identity: %v", err)
	}
	pair, err := s.tokens.Issue(id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "issue tokens: %v", err)
	}
	return &identityv1.CreateAnonymousResponse{
		IdentityId:    id,
		AccessToken:   pair.AccessToken,
		RefreshToken:  pair.RefreshToken,
		RecoveryCode:  plain,
		ExpiresAtUnix: pair.ExpiresAt.Unix(),
	}, nil
}

func (s *Server) Recover(ctx context.Context, req *identityv1.RecoverRequest) (*identityv1.RecoverResponse, error) {
	if req.GetRecoveryCode() == "" {
		return nil, status.Error(codes.InvalidArgument, "recovery_code required")
	}
	hash := auth.HashRecoveryCode(req.GetRecoveryCode())
	ident, err := s.store.GetByRecoveryHash(ctx, hash)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "unknown recovery code")
		}
		return nil, status.Errorf(codes.Internal, "lookup: %v", err)
	}

	plain, newHash, err := auth.NewRecoveryCode()
	if err != nil {
		return nil, status.Errorf(codes.Internal, "recovery code: %v", err)
	}
	if err := s.store.RotateRecoveryHash(ctx, ident.ID, newHash); err != nil {
		return nil, status.Errorf(codes.Internal, "rotate recovery: %v", err)
	}

	pair, err := s.tokens.Issue(ident.ID)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "issue tokens: %v", err)
	}
	return &identityv1.RecoverResponse{
		IdentityId:    ident.ID,
		AccessToken:   pair.AccessToken,
		RefreshToken:  pair.RefreshToken,
		RecoveryCode:  plain,
		ExpiresAtUnix: pair.ExpiresAt.Unix(),
	}, nil
}

func (s *Server) ValidateToken(_ context.Context, req *identityv1.ValidateTokenRequest) (*identityv1.ValidateTokenResponse, error) {
	id, err := s.tokens.ParseAccess(req.GetAccessToken())
	if err != nil {
		return &identityv1.ValidateTokenResponse{Valid: false}, nil
	}
	return &identityv1.ValidateTokenResponse{IdentityId: id, Valid: true}, nil
}

func (s *Server) Refresh(_ context.Context, req *identityv1.RefreshRequest) (*identityv1.RefreshResponse, error) {
	id, err := s.tokens.ParseRefresh(req.GetRefreshToken())
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid refresh token")
	}
	pair, err := s.tokens.Issue(id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "issue tokens: %v", err)
	}
	return &identityv1.RefreshResponse{
		AccessToken:   pair.AccessToken,
		RefreshToken:  pair.RefreshToken,
		ExpiresAtUnix: pair.ExpiresAt.Unix(),
	}, nil
}
