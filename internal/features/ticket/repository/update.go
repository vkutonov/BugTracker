package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (r *TicketRepository) UpdatetTicket(
	ctx context.Context,
	userID uuid.UUID,
	ticketID uuid.UUID,
	input domain.UpdateTicketInput,
) (domain.TicketDetails, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	query := `
	with updated as (
		update bugtracker.ticket as t
		set title = $2,
			description = $3,
			steps = $4,
			priority = $5,
			updated_at = timezone('UTC', now()),
			version = t.version + 1
		where t.id = $1
			and exists (
				select 1
				from bugtracker.member_ship as m
				where m.project_id = t.project_id
					and m.user_id = $6
					and (m.role = 'Owner' or t.author_id = m.user_id)
			)
		returning t.*
	)
	select
		t.*,
		author.name as author_name,
		assignee.name as assignee_name,
		author_member.role as author_role
	from updated as t
	join bugtracker."user" as author on author.id = t.author_id
	left join bugtracker."user" as assignee on assignee.id = t.assigned_id
	left join bugtracker.member_ship as author_member
		on author_member.user_id = t.author_id
		and author_member.project_id = t.project_id
	`

	rows, err := r.pool.Query(
		ctx,
		query,
		ticketID,
		input.Title,
		input.Description,
		input.Steps,
		input.Priority,
		userID,
	)
	if err != nil {
		return domain.TicketDetails{}, err
	}

	ticket, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[domain.TicketDetails])
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.TicketDetails{}, common.ErrTicketNotFound
	}

	return ticket, err
}
