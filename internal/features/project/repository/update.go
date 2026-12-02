package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (r *ProjectRepository) Update(
	ctx context.Context,
	projectID, userID uuid.UUID,
	name, description *string,
) (domain.ProjectWithRole, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	query := `
		UPDATE bugtracker.project AS p
		SET name = COALESCE($3, p.name),
			description = COALESCE($4, p.description),
			updated_at = timezone('UTC', now())
		FROM bugtracker.member_ship AS m
		WHERE p.id = $1
			AND m.project_id = p.id
			AND m.user_id = $2
			AND m.role = 'Owner'
		RETURNING p.id, p.code, p.name, p.description, p.created_at, m.role
	`

	rows, err := r.pool.Query(
		ctx,
		query,
		projectID,
		userID,
		name,
		description,
	)
	if err != nil {
		return domain.ProjectWithRole{}, err
	}

	return collectProject(rows)
}
