package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (r *UserRepository) CreateSession(ctx context.Context, session domain.Session) error {

	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	query := `
	INSERT INTO bugtracker.session (id, token_hash, user_id, expires_at)
	VALUES ($1, $2, $3, $4)
	`

	_, err := r.pool.Exec(
		ctx,
		query,
		session.ID,
		session.TokenHash,
		session.UserID,
		session.ExpiresAt,
	)

	return err
}

func (r *UserRepository) UpdateSession(ctx context.Context, oldHash, newHash string, now time.Time) (domain.Session, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	var session domain.Session

	query := `
	UPDATE bugtracker.session
	SET token_hash = $1 
	WHERE token_hash = $2 AND expires_at > $3
	RETURNING id, token_hash, user_id, expires_at;
	`

	err := r.pool.QueryRow(
		ctx,
		query,
		newHash,
		oldHash,
		now,
	).Scan(&session.ID, &session.TokenHash, &session.UserID, &session.ExpiresAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Session{}, common.ErrUnauthorized
	}

	if err != nil {
		return domain.Session{}, nil
	}

	return session, nil
}

func (r *UserRepository) DeleteSession(ctx context.Context, tokenHash string) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	query := `
	DELETE FROM bugtracker.session WHERE token_hash = $1
	`

	_, err := r.pool.Exec(
		ctx,
		query,
		tokenHash,
	)

	return err
}
