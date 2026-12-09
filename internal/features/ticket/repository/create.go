package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (r *TicketRepository) Create(
	ctx context.Context,
	projectID uuid.UUID,
	authorID uuid.UUID,
	ticket *domain.Ticket,
) (domain.Ticket, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	created := *ticket
	created.ProjectID = projectID
	created.AuthorId = authorID

	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		query := `
		SELECT id
		FROM bugtracker.project
		WHERE id = $1
		FOR UPDATE;
		`

		var lockedID uuid.UUID
		err := tx.QueryRow(ctx, query, projectID).Scan(&lockedID)

		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return common.ErrProjectNotFound
			}
			return fmt.Errorf("lock project:%w", err)
		}

		query = `
		INSERT INTO bugtracker.ticket (
			id, project_id, number, title, description, steps, priority, author_id
		)
		
		SELECT $1::uuid, $2::uuid,
		       (SELECT COALESCE(MAX(number), 0) + 1
		        FROM bugtracker.ticket
		        WHERE project_id = $2),
		       $3::text, $4::text, $5::text, $6::text, $7::uuid
		WHERE EXISTS (
			SELECT 1
			FROM bugtracker.member_ship AS m
			WHERE m.project_id = $2
			  AND m.user_id = $7
			  AND m.role IN ('Tester', 'Owner')
		)
		RETURNING number, version, status, created_at;
		`

		err = tx.QueryRow(
			ctx,
			query,
			created.ID,
			created.ProjectID,
			created.Title,
			created.Description,
			created.Steps,
			created.Priority,
			created.AuthorId,
		).Scan(
			&created.Number,
			&created.Version,
			&created.Status,
			&created.CreatedAt,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return common.ErrTicketWriteForbidden
		}
		return err
	})
	if err != nil {
		return domain.Ticket{}, err
	}

	return created, nil
}
