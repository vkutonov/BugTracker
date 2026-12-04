package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (r *MembershipRepository) RoleInProject(
	ctx context.Context,
	userID, projectID uuid.UUID,
) (domain.MembershipRole, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	query := `
		SELECT role
		FROM bugtracker.member_ship
		WHERE user_id = $1 AND project_id = $2
	`

	var role string
	err := r.pool.QueryRow(
		ctx,
		query,
		userID,
		projectID,
	).Scan(&role)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", common.ErrProjectNotFound
	}

	return domain.MembershipRole(role), err

}
