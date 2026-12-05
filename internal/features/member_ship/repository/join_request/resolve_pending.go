package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (r *JoinRequestRepository) ResolvePending(
	ctx context.Context,
	requestID, actorID uuid.UUID,
	status domain.JoinRequestStatus,
	role domain.MembershipRole,
) (*domain.Membership, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	var member *domain.Membership

	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var applicantID, projectID uuid.UUID

		query := `
		SELECT jr.user_id, jr.project_id
		FROM bugtracker.join_request AS jr
		JOIN bugtracker.project AS p ON p.id = jr.project_id
		WHERE jr.id = $1
		`
		err := tx.QueryRow(
			ctx,
			query,
			requestID,
		).Scan(&applicantID, &projectID)
		if errors.Is(err, pgx.ErrNoRows) {
			return common.ErrJoinRequestNotFound
		}

		if err != nil {
			return err
		}

		if status == domain.JoinRequestCancelled {
			if actorID != applicantID {
				return common.ErrJoinRequestNotFound
			}
		} else {
			var actorRole string
			err = tx.QueryRow(ctx, `
				SELECT role
				FROM bugtracker.member_ship
				WHERE user_id = $1 AND project_id = $2
			`, actorID, projectID).Scan(&actorRole)
			if errors.Is(err, pgx.ErrNoRows) {
				return common.ErrJoinRequestNotFound
			}

			if err != nil {
				return err
			}
			if actorRole != string(domain.Owner) {
				return common.ErrProjectForbidden
			}
		}

		tag, err := tx.Exec(ctx, `
			UPDATE bugtracker.join_request
			SET status = $1,
				decided_at = timezone('UTC', now()),
				decided_by_id = $2
			WHERE id = $3 AND status = 'Pending'
		`, string(status), actorID, requestID)
		if err != nil {
			return err
		}

		if tag.RowsAffected() == 0 {
			return common.ErrJoinRequestNotPending
		}

		if status != domain.JoinRequestApproved {
			return nil
		}

		member = domain.NewMembership(applicantID, projectID, role)

		tag, err = tx.Exec(ctx, `
			INSERT INTO bugtracker.member_ship (id, user_id, project_id, role, joined_at)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (user_id, project_id) DO NOTHING
		`, member.ID, member.UserID, member.ProjectID, member.Role, member.JoinedAt.UTC())

		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return common.ErrAlreadyProjectMember
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return member, nil

}
