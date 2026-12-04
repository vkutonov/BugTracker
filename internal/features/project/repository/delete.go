package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/common"
)

func (r *ProjectRepository) Delete(ctx context.Context, projectID uuid.UUID, ownerID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	query := `
	DELETE FROM bugtracker.project AS p
	WHERE p.id = $1
		AND EXISTS (
			SELECT 1
			FROM bugtracker.member_ship AS m
			WHERE m.project_id = p.id
				AND m.user_id = $2
				AND m.role = 'Owner'
		);
	`

	tag, err := r.pool.Exec(
		ctx,
		query,
		projectID,
		ownerID,
	)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return common.ErrProjectNotFound
	}

	return nil
}
