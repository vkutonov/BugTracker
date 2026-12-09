package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
)

func (r *TicketRepository) TakeIfOpen(
	ctx context.Context,
	userID, ticketID uuid.UUID,
	deadline time.Time,
	planningBasis string,
) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	query := `
	update bugtracker.ticket as t
	set assigned_id = $1,
		deadline = $3,
		planning_basis = $4,
		status = 'InProgress',
		version = version + 1,
		updated_at = timezone('UTC', now())
	where t.id = $2
		and t.status = 'Open'
		and exists(
			select 1
			from bugtracker.member_ship as m
			where m.project_id = t.project_id
				and m.user_id = $1
				and m.role in ('Developer', 'Owner')
		)
	`

	tag, err := r.pool.Exec(
		ctx,
		query,
		userID,
		ticketID,
		deadline,
		planningBasis,
	)

	if err != nil {
		return false, err
	}

	return tag.RowsAffected() == 1, nil
}
