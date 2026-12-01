package repository

import (
	"context"

	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (r *UserRepository) Create(
	ctx context.Context,
	user *domain.User,
) error
