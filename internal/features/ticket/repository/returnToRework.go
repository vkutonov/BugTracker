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

func (r *TicketRepository) ReturnToRework(
	ctx context.Context,
	userID, ticketID, expectedResultID uuid.UUID,
	text string,
) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	var returned bool
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		const reopenTicket = `
			UPDATE bugtracker.ticket AS t
			SET status = 'Open',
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

		tag, err := tx.Exec(ctx, reopenTicket, ticketID, userID)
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
			return fmt.Errorf("find latest fix result for ticket %s: %w", ticketID, err)
		}

		if resultID != expectedResultID {
			return common.ErrTicketStateConflict
		}

		feedback := domain.NewFeedback(resultID, userID, text)

		const insertConfirmation = `
			INSERT INTO bugtracker.feedback (
			    id, fix_result, back_text, author_id, created_at
			)
			VALUES ($1, $2, $3, $4, $5)
		`

		_, err = tx.Exec(ctx, insertConfirmation,
			feedback.ID,
			feedback.FixResultID,
			feedback.Text,
			feedback.AuthorID,
			feedback.CreatedAt,
		)
		if err != nil {
			return err
		}

		returned = true
		return nil
	})
	if errors.Is(err, common.ErrTicketStateConflict) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return returned, nil
}
