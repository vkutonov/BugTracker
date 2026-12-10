package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (r *JoinRequestRepository) ListPendingByProject(
	ctx context.Context,
	projectID uuid.UUID,
) ([]domain.JoinRequestWithApplicant, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	query := `
	SELECT jr.id, jr.user_id, jr.project_id, jr.status, jr.created_at, u.name
	FROM bugtracker.join_request AS jr
	JOIN bugtracker.user AS u ON u.id = jr.user_id
	WHERE jr.project_id = $1 AND jr.status = 'Pending'
	ORDER BY jr.created_at DESC, jr.id
	`

	rows, err := r.pool.Query(
		ctx,
		query,
		projectID,
	)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, scanJoinRequestWithApplicant)
}

func scanJoinRequestWithApplicant(row pgx.CollectableRow) (domain.JoinRequestWithApplicant, error) {
	var item domain.JoinRequestWithApplicant
	var status string

	if err := row.Scan(
		&item.ID,
		&item.UserID,
		&item.ProjectID,
		&status,
		&item.CreatedAt,
		&item.ApplicantName,
	); err != nil {
		return domain.JoinRequestWithApplicant{}, err
	}

	item.Status = domain.JoinRequestStatus(status)
	return item, nil
}
