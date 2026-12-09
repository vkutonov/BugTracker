package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (r *TicketRepository) ListFixAttempts(
	ctx context.Context,
	ticketID uuid.UUID,
) ([]domain.TicketAttempt, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	query := `
		SELECT
			fr.id, fr.ticket_id, fr.attempt, fr.description,
			fr.links, fr.release, fr.author_id, fr.submitted_at,
			author.name,
			CASE
				WHEN fb.id IS NOT NULL THEN 'feedback'
				WHEN fc.id IS NOT NULL THEN 'confirmation'
			END AS review_kind,
			COALESCE(fb.back_text, fc.comment) AS review_text,
			reviewer.name,
			COALESCE(fb.created_at, fc.confirmed_at) AS reviewed_at
		FROM bugtracker.fix_result AS fr
		JOIN bugtracker."user" AS author ON author.id = fr.author_id
		LEFT JOIN bugtracker.feedback AS fb ON fb.fix_result = fr.id
		LEFT JOIN bugtracker.fix_confirmation AS fc ON fc.fix_result_id = fr.id
		LEFT JOIN bugtracker."user" AS reviewer
			ON reviewer.id = COALESCE(fb.author_id, fc.author_id)
		WHERE fr.ticket_id = $1
		ORDER BY fr.attempt
	`

	rows, err := r.pool.Query(ctx, query, ticketID)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	attempts := make([]domain.TicketAttempt, 0)
	for rows.Next() {
		var item domain.TicketAttempt
		var kind, reviewText, reviewerName *string
		var reviewedAt *time.Time

		err := rows.Scan(
			&item.ID, &item.TicketID, &item.Attempt, &item.Description,
			&item.Links, &item.Release, &item.AuthorID, &item.SubmittedAt,
			&item.AuthoName,
			&kind, &reviewText, &reviewerName, &reviewedAt,
		)
		if err != nil {
			return nil, err
		}

		if kind != nil && reviewerName != nil && reviewedAt != nil {
			item.Review = &domain.AttemptReview{
				Kind:       *kind,
				Text:       reviewText,
				AuthorName: *reviewerName,
				CreatedAt:  *reviewedAt,
			}
		}
		attempts = append(attempts, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return attempts, nil
}
