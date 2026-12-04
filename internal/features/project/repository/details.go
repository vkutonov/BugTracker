package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (r *ProjectRepository) FindById(
	ctx context.Context,
	projectID, userID uuid.UUID,
) (domain.ProjectWithRole, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	query := `
	SELECT p.id, p.code, p.name, p.description, p.created_at, m.role
	FROM bugtracker.project AS p
	JOIN bugtracker.member_ship AS m ON p.id = m.project_id
	WHERE p.id = $1 AND m.user_id = $2
	`

	rows, err := r.pool.Query(
		ctx,
		query,
		projectID,
		userID,
	)
	if err != nil {
		return domain.ProjectWithRole{}, err
	}

	return collectProject(rows)
}

func collectProject(rows pgx.Rows) (domain.ProjectWithRole, error) {
	project, err := pgx.CollectOneRow(rows, scanProjectWithRole)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ProjectWithRole{}, common.ErrProjectNotFound
	}

	return project, err
}
