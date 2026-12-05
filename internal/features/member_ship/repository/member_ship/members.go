package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (r *MembershipRepository) ListByProject(ctx context.Context, projectID uuid.UUID) ([]domain.MembershipWithName, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	query := `
	SELECT m.id, m.user_id, m.project_id, m.role, m.joined_at, u.name
	FROM bugtracker.member_ship AS m
	JOIN bugtracker.user AS u ON u.id = m.user_id
	WHERE m.project_id = $1
	ORDER BY m.joined_at, m.id
	`

	rows, err := r.pool.Query(
		ctx,
		query,
		projectID,
	)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, scanMember)
}

func scanMember(row pgx.CollectableRow) (domain.MembershipWithName, error) {
	var member domain.MembershipWithName
	var role string

	err := row.Scan(
		&member.ID, &member.UserID, &member.ProjectID,
		&role, &member.JoinedAt, &member.Name,
	)
	member.Role = domain.MembershipRole(role)
	return member, err
}

func (r *MembershipRepository) ChangeMember(
	ctx context.Context,
	memberID, actorID uuid.UUID,
	newRole *domain.MembershipRole,
) (domain.MembershipWithName, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	var member domain.MembershipWithName
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var actorRole, currentRole string

		query := `
			SELECT target.id, target.user_id, target.project_id,
				target.role, target.joined_at, u.name, actor.role
			FROM bugtracker.member_ship AS target
			JOIN bugtracker.member_ship AS actor
				ON actor.project_id = target.project_id AND actor.user_id = $2
			JOIN bugtracker.user AS u ON u.id = target.user_id
			WHERE target.id = $1
		`

		err := tx.QueryRow(
			ctx,
			query,
			memberID,
			actorID,
		).Scan(&member.ID, &member.UserID, &member.ProjectID,
			&currentRole, &member.JoinedAt, &member.Name, &actorRole)
		if errors.Is(err, pgx.ErrNoRows) {
			return common.ErrMembershipNotFound
		}

		if err != nil {
			return err
		}

		if actorRole != string(domain.Owner) {
			return common.ErrProjectForbidden
		}

		member.Role = domain.MembershipRole(currentRole)
		if member.Role == domain.Owner {
			return common.ErrOwnerMembershipProtected
		}

		if newRole == nil || (member.Role == domain.Developer && *newRole == domain.Tester) {
			_, err = tx.Exec(ctx, `
				UPDATE bugtracker.ticket
				SET status = 'Open',
				    assigned_id = NULL,
				    deadline = NULL,
				    planning_basis = NULL,
				    version = version + 1,
				    updated_at = timezone('UTC', now())
				WHERE project_id = $1 AND assigned_id = $2 AND status = 'InProgress'
			`, member.ProjectID, member.UserID)
			if err != nil {
				return err
			}
		}

		if newRole == nil {
			_, err = tx.Exec(ctx, `DELETE FROM bugtracker.member_ship WHERE id = $1`, memberID)
			return err
		}

		_, err = tx.Exec(ctx, `UPDATE bugtracker.member_ship SET role = $2 WHERE id = $1`, memberID, string(*newRole))
		if err != nil {
			return err
		}

		member.Role = *newRole
		return nil
	})
	if err != nil {
		return domain.MembershipWithName{}, err
	}

	return member, nil
}
