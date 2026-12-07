package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/common"
)

func (r *TicketRepository) DeleteTicket(
	ctx context.Context,
	projectID uuid.UUID,
	ticketID uuid.UUID,
) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	query := `
	DELETE FROM bugtracker.ticket
	WHERE project_id = $1 AND id = $2; 
	`

	tag, err := r.pool.Exec(ctx, query, projectID, ticketID)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return common.ErrProjectNotFound
	}

	return nil
}
