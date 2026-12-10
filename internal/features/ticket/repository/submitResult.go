package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (r *TicketRepository) SubmitFixResult(
	ctx context.Context,
	result *domain.FixResult,
) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	var attemp int

	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		query := `
		update bugtracker.ticket as t
		set status = 'InReview',
			version = version + 1,
			updated_at = timezone('UTC', now())
		where t.id = $1
			and t.status = 'InProgress'
			and t.assigned_id = $2
			and exists (
				select 1
				from bugtracker.member_ship as m
				where m.project_id = t.project_id
				 and m.user_id = $2
			)	
		`

		tag, err := tx.Exec(ctx, query, result.TicketID, result.AuthorID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return nil
		}

		query = `
		insert into bugtracker.fix_result (
			id, ticket_id, attempt, description, links, release, author_id, submitted_at
		)
		values (
			$1, $2,
			(select coalesce(max(attempt), 0) + 1
			 from bugtracker.fix_result where ticket_id = $2),
			 $3, $4, $5, $6, $7
		)
		returning attempt
		`

		return tx.QueryRow(ctx, query, result.ID, result.TicketID, result.Description, result.Links, result.Release, result.AuthorID, result.SubmittedAt.UTC()).Scan(&attemp)
	})

	if err != nil {
		return false, err
	}

	if attemp == 0 {
		return false, nil
	}

	result.Attempt = attemp
	return true, nil
}
