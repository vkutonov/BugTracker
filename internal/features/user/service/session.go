package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/auth"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (s *UserService) issueSession(ctx context.Context, userID uuid.UUID) (domain.AuthTokens, error) {

	accessToken, err := s.tokenIssuer.GenerateToken(userID.String())
	if err != nil {
		return domain.AuthTokens{}, err
	}

	refreshToken, tokenHash, err := s.tokenIssuer.GenerateRefreshToken()
	if err != nil {
		return domain.AuthTokens{}, err
	}

	expiresAt := time.Now().UTC().Add(s.tokenIssuer.RefreshTTL())

	session := domain.Session{
		ID:        uuid.New(),
		TokenHash: tokenHash,
		UserID:    userID,
		ExpiresAt: expiresAt,
	}

	if err := s.userRepository.CreateSession(ctx, session); err != nil {
		return domain.AuthTokens{}, err
	}

	return domain.AuthTokens{
		AccessToken:      accessToken,
		RefreshToken:     refreshToken,
		RefreshExpiresAt: expiresAt,
	}, nil
}

func (s *UserService) Refresh(ctx context.Context, oldRefresh string) (domain.AuthTokens, error) {

	refresh, newHash, err := s.tokenIssuer.GenerateRefreshToken()
	if err != nil {
		return domain.AuthTokens{}, err
	}

	session, err := s.userRepository.UpdateSession(ctx, auth.HashToken(oldRefresh), newHash, time.Now().UTC())
	if err != nil {
		return domain.AuthTokens{}, err
	}

	access, err := s.tokenIssuer.GenerateToken(session.UserID.String())
	if err != nil {
		return domain.AuthTokens{}, err
	}

	return domain.AuthTokens{
		AccessToken:      access,
		RefreshToken:     refresh,
		RefreshExpiresAt: session.ExpiresAt,
	}, nil

}

func (s *UserService) Logout(ctx context.Context, refresh string) error {
	return s.userRepository.DeleteSession(ctx, auth.HashToken(refresh))
}
