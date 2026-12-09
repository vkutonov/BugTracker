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
	ticketID uuid.UUID,
) (domain.TicketDetails, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	query := `
	select 
		t.*,
		author.name as author_name,
		assignee.name as assignee_name,
		author_member.role as author_role
	from bugtracker.ticket as t
	join bugtracker."user" as author on author.id = t.author_id
	left join bugtracker."user" as assignee on assignee.id = t.assigned_id
	left join bugtracker.member_ship as author_member
		on author_member.user_id = t.author_id
		and author_member.project_id = t.project_id
	where t.id = $1
	`

	rows, err := r.pool.Query(
		ctx,
		query,
		ticketID,
	)

	if err != nil {
		return domain.TicketDetails{}, err
	}

	ticket, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[domain.TicketDetails])

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.TicketDetails{}, common.ErrTicketNotFound
		}
	}

	return ticket, err
}
