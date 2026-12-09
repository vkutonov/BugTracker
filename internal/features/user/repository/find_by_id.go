package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (r *UserRepository) FindByID(ctx context.Context, userID uuid.UUID) (domain.UserView, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	var userView domain.UserView

	query := `
	SELECT id, name, email
	FROM bugtracker.user
	WHERE id = $1;
	`

	err := r.pool.QueryRow(
		ctx,
		query,
		userID,
	).Scan(&userView.ID, &userView.Name, &userView.Email)

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.UserView{}, common.ErrUserNotFound
	}

	if err != nil {
		return domain.UserView{}, err
	}

	return userView, nil
}
