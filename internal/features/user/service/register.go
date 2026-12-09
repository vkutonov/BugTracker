package service

import (
	"context"
	"fmt"

	"github.com/vkutonov/BugTracker/internal/core/domain"
	"golang.org/x/crypto/bcrypt"
)

func (s *UserService) Register(
	ctx context.Context,
	name string,
	email string,
	password string,
) (domain.AuthTokens, error) {

	ph, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return domain.AuthTokens{}, fmt.Errorf("failed to generate hash")
	}

	user := domain.NewUser(
		name,
		email,
		string(ph),
	)

	if err := s.userRepository.Create(ctx, user); err != nil {
		return domain.AuthTokens{}, fmt.Errorf("failed to create from repository:%w", err)
	}

	return s.issueSession(ctx, user.ID)

}
