package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (r *TicketRepository) Details(
	ctx context.Context,
	projectID uuid.UUID,
	ticketID uuid.UUID,
) (domain.Ticket, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	query := `
	SELECT id, version, project_id, number, title, description, priority, status, steps, author_id, assigned_id, deadline, planning_basis, created_at, updated_at
	FROM bugtracker.ticket AS t
	WHERE t.project_id = $1 AND t.id = $2;
	`

	rows, err := r.pool.Query(
		ctx,
		query,
		projectID,
		ticketID,
	)

	if err != nil {
		return domain.Ticket{}, err
	}

	ticket, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[domain.Ticket])
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Ticket{}, common.ErrticketNotFound
	}

	return ticket, err
}
