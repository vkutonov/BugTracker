package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (r *JoinRequestRepository) CreateJoinRequest(ctx context.Context, joinRequest *domain.JoinRequest, code string) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {

		queryExists := `
		SELECT id
		FROM bugtracker.project
		WHERE code = $1
		FOR UPDATE
		`

		var projectID uuid.UUID

		err := tx.QueryRow(
			ctx,
			queryExists,
			code,
		).Scan(&projectID)

		if errors.Is(err, pgx.ErrNoRows) {
			return common.ErrProjectNotFound
		}

		if err != nil {
			return err
		}

		queryExistMembership := `
		SELECT EXISTS (
			SELECT 1
			FROM bugtracker.member_ship AS m
			WHERE m.project_id = $1 AND m.user_id = $2
		)
		`

		var alreadyMember bool

		err = tx.QueryRow(
			ctx,
			queryExistMembership,
			projectID,
			joinRequest.UserID,
		).Scan(&alreadyMember)
		if err != nil {
			return err
		}

		if alreadyMember {
			return common.ErrAlreadyProjectMember
		}

		query := `
		INSERT INTO bugtracker.join_request (id, user_id, project_id, status, created_at)
		VALUES ($1, $2, $3, $4, $5);
		`

		_, err = tx.Exec(
			ctx,
			query,
			joinRequest.ID,
			joinRequest.UserID,
			projectID,
			joinRequest.Status,
			joinRequest.CreatedAt,
		)

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) &&
			pgErr.Code == "23505" &&
			pgErr.ConstraintName == "join_request_one_pending_per_user_project" {
			return common.ErrJoinRequestExists
		}

		if err != nil {
			return err
		}

		joinRequest.ProjectID = projectID
		return nil
	})
}
