package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/common"
)

func (r *TicketRepository) DeleteTicket(
	ctx context.Context,
	projectID uuid.UUID,
	ticketID, userID uuid.UUID,
) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	query := `
	DELETE FROM bugtracker.ticket AS t
	WHERE t.project_id = $1 AND t.id = $2
	  AND EXISTS (
	      SELECT 1
	      FROM bugtracker.member_ship AS m
	      WHERE m.project_id = t.project_id
	        AND m.user_id = $3
	        AND m.role IN ('Tester', 'Owner')
	  )
	`

	tag, err := r.pool.Exec(ctx, query, projectID, ticketID, userID)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return common.ErrTicketNotFound
	}

	return nil
}
