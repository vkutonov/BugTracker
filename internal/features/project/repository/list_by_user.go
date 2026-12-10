package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (r *ProjectRepository) ListByUser(
	ctx context.Context,
	userID uuid.UUID,
) ([]domain.ProjectWithRole, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	query := `
	SELECT p.id, p.code, p.name, p.description, p.created_at, m.role
	FROM bugtracker.project AS p
	JOIN bugtracker.member_ship AS m ON m.project_id = p.id
	WHERE m.user_id = $1
	ORDER BY p.created_at DESC, p.id
	`

	rows, err := r.pool.Query(
		ctx,
		query,
		userID,
	)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, scanProjectWithRole)

}

func scanProjectWithRole(row pgx.CollectableRow) (domain.ProjectWithRole, error) {
	var project domain.ProjectWithRole

	var role string

	if err := row.Scan(
		&project.ID,
		&project.Code,
		&project.Name,
		&project.Description,
		&project.CreatedAt,
		&role,
	); err != nil {
		return domain.ProjectWithRole{}, err
	}

	project.Role = domain.MembershipRole(role)
	return project, nil
}
