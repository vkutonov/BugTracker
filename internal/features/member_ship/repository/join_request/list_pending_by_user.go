package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (r *JoinRequestRepository) ListPendingByUser(
	ctx context.Context,
	userID uuid.UUID,
) ([]domain.JoinRequestWithProject, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	query := `
	SELECT jr.id, jr.user_id, jr.project_id, p.code, p.name, jr.status, jr.created_at
	FROM bugtracker.join_request AS jr
	JOIN bugtracker.project AS p ON p.id = jr.project_id
	WHERE jr.user_id = $1 AND jr.status = 'Pending'
	ORDER BY jr.created_at DESC, jr.id
	`

	rows, err := r.pool.Query(
		ctx,
		query,
		userID,
	)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, scanJoinRequestListItem)
}

func scanJoinRequestListItem(row pgx.CollectableRow) (domain.JoinRequestWithProject, error) {
	var item domain.JoinRequestWithProject

	var status string

	if err := row.Scan(
		&item.ID,
		&item.UserID,
		&item.ProjectID,
		&item.ProjectCode,
		&item.ProjectName,
		&status,
		&item.CreatedAt,
	); err != nil {
		return domain.JoinRequestWithProject{}, err
	}

	item.Status = domain.JoinRequestStatus(status)
	return item, nil
}
