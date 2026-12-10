package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (r *TicketRepository) GetTickets(
	ctx context.Context,
	projectID uuid.UUID,
	priority *domain.TicketPriority,
	assigneeID *uuid.UUID,
) ([]domain.TicketWithPeople, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	query := `
	select t.*, author.name as author_name, assignee.name as assignee_name
	from bugtracker.ticket as t
	join bugtracker."user" as author on author.id = t.author_id
	left join bugtracker."user" as assignee on assignee.id = t.assigned_id
	where t.project_id = $1
		and ($2::text is null or t.priority = $2::text)
		and ($3::uuid is null or t.assigned_id = $3::uuid)
	order by t.number;
	`

	rows, err := r.pool.Query(
		ctx,
		query,
		projectID,
		priority,
		assigneeID,
	)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, pgx.RowToStructByName[domain.TicketWithPeople])
}
