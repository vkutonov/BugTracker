package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (r *UserRepository) Create(
	ctx context.Context,
	user *domain.User,
) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	query := `
	INSERT INTO bugtracker.user (id, name, email, password_hash, created_at)
	VALUES ($1,$2,$3,$4,$5);
	`

	_, err := r.pool.Exec(
		ctx,
		query,
		user.ID,
		user.Name,
		user.Email,
		user.PasswordHash,
		user.CreatedAt,
	)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) &&
		pgErr.Code == "23505" &&
		pgErr.ConstraintName == "user_email_key" {
		return common.ErrEmailTaken
	}

	return err
}
