package repository

import (
	"context"

	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (r *UserRepository) FindByEmail(
	ctx context.Context,
	email string,
) (*domain.User, error)
