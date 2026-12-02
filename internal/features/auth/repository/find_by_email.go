package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (r *UserRepository) FindByEmail(
	ctx context.Context,
	email string,
) (*domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	query := `
	SELECT id, name, email, password_hash, created_at, updated_at
	FROM bugtracker.user
	WHERE email = $1;
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		email,
	)

	var user domain.User

	err := row.Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.PasswordHash,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, common.ErrUserNotFound
	}

	if err != nil {
		return nil, err
	}

	return &user, nil
}
