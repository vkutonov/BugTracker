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

func (r *TicketRepository) ConfirmFix(
	ctx context.Context,
	userID, ticketID, expectedResultID uuid.UUID,
	comment *string,
) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	var confirmed bool
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		const closeTicket = `
			UPDATE bugtracker.ticket AS t
			SET status = 'Resolved',
			    version = version + 1,
			    updated_at = timezone('UTC', now())
			WHERE t.id = $1
			  AND t.status = 'InReview'
			  AND EXISTS (
			      SELECT 1
			      FROM bugtracker.member_ship AS m
			      WHERE m.project_id = t.project_id
			        AND m.user_id = $2
			        AND m.role IN ('Tester', 'Owner')
			  )
		`

		tag, err := tx.Exec(ctx, closeTicket, ticketID, userID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return nil
		}

		const latestResult = `
			SELECT id
			FROM bugtracker.fix_result
			WHERE ticket_id = $1
			ORDER BY attempt DESC
			LIMIT 1
		`

		var resultID uuid.UUID
		if err := tx.QueryRow(ctx, latestResult, ticketID).Scan(&resultID); err != nil {
			return fmt.Errorf("find fix result for ticket %s: %w", ticketID, err)
		}

		if resultID != expectedResultID {
			return common.ErrTicketStateConflict
		}

		confirmation := domain.NewFixConfirmation(resultID, userID, comment)

		const insertConfirmation = `
			INSERT INTO bugtracker.fix_confirmation (
			    id, fix_result_id, comment, author_id, confirmed_at
			)
			VALUES ($1, $2, $3, $4, $5)
		`

		_, err = tx.Exec(ctx, insertConfirmation,
			confirmation.ID,
			confirmation.FixResultID,
			confirmation.Comment,
			confirmation.AuthorID,
			confirmation.ConfirmedAt,
		)
		if err != nil {
			return err
		}

		confirmed = true
		return nil
	})
	if errors.Is(err, common.ErrTicketStateConflict) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return confirmed, nil
}
