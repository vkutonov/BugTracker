package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
	"golang.org/x/crypto/bcrypt"
)

func (s *UserService) Login(
	ctx context.Context,
	email string,
	password string,
) (domain.AuthTokens, error) {
	user, err := s.userRepository.FindByEmail(ctx, email)
	if errors.Is(err, common.ErrUserNotFound) {
		return domain.AuthTokens{}, common.InvalidCredentials
	}
	if err != nil {
		return domain.AuthTokens{}, fmt.Errorf("failed to get user from repository:%w", err)
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return domain.AuthTokens{}, common.InvalidCredentials
	}
	if err != nil {
		return domain.AuthTokens{}, fmt.Errorf("failed to compare hash with pass:%w", err)
	}

	return s.issueSession(ctx, user.ID)
}
