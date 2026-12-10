package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *TicketRepository) GetAuthorTicketName(
	ctx context.Context,
	authorID uuid.UUID,
) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	var name string

	query := `
	SELECT name 
	FROM bugtracker.user AS u
	WHERE u.id = $1;
	`

	err := r.pool.QueryRow(
		ctx,
		query,
		authorID,
	).Scan(&name)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", fmt.Errorf("Not found:%w", err)
		}
		return "", err
	}

	return name, nil

}
