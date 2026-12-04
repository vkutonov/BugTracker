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
) (string, error) {

	ph, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return "", fmt.Errorf("failed to generate hash")
	}

	user := domain.NewUser(
		name,
		email,
		string(ph),
	)

	if err := s.userRepository.Create(ctx, user); err != nil {
		return "", fmt.Errorf("failed to created from repository:%w", err)
	}

	return s.tokenIssuer.GenerateToken(user.ID.String())

}
