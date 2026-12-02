package repository

import "github.com/vkutonov/BugTracker/internal/core/repository"

type ProjectRepository struct {
	pool *repository.Pool
}

func NewProjectRepository(pool *repository.Pool) *ProjectRepository {
	return &ProjectRepository{pool: pool}
}
