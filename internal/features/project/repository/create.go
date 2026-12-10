package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (r *ProjectRepository) CreateProject(
	ctx context.Context,
	project *domain.Project,
	owner *domain.Membership,
) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOpTimeout())
	defer cancel()

	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		query := `
		INSERT INTO bugtracker.project (id, code, name, description, created_at)
		VALUES ($1,$2,$3,$4,$5);
		`

		_, err := tx.Exec(
			ctx,
			query,
			project.ID,
			project.Code,
			project.Name,
			project.Description,
			project.CreatedAt.UTC(),
		)

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) &&
			pgErr.Code == "23505" &&
			pgErr.ConstraintName == "project_code_key" {
			return common.ErrProjectCodeExists
		}

		if err != nil {
			return err
		}

		queryMember := `
		INSERT INTO bugtracker.member_ship (id, user_id, project_id, role, joined_at)
		VALUES ($1, $2, $3, $4, $5)
		`

		_, err = tx.Exec(
			ctx,
			queryMember,
			owner.ID,
			owner.UserID,
			owner.ProjectID,
			string(owner.Role),
			owner.JoinedAt.UTC(),
		)

		return err
	})

}
