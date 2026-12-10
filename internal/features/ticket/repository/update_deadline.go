package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
)

func (r *TicketRepository) UpdateDeadline(
	ctx context.Context,
	userID, ticketID uuid.UUID,
	deadline time.Time,
) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	query := `
	update bugtracker.ticket as t
	set deadline = $3,
		version = version + 1,
		updated_at = timezone('UTC', now())
	where t.id = $2
	 and t.status in ('InProgress', 'InReview')
	 and exists (
		select 1
		from bugtracker.member_ship as m
		where m.project_id = t.project_id
			and m.user_id = $1
			and (m.role = 'Owner' or t.assigned_id = m.user_id)
	 )
	`

	tag, err := r.pool.Exec(ctx, query, userID, ticketID, deadline)
	if err != nil {
		return false, err
	}

	return tag.RowsAffected() == 1, nil
}
