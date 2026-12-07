package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (s *TicketService) checkTicketWriteAccess(
	ctx context.Context,
	projectID, userID uuid.UUID,
) error {
	project, err := s.getProject.GetProject(ctx, projectID, userID)
	if err != nil {
		return err
	}

	if project.Role == domain.Owner || project.Role == domain.Tester {
		return nil
	}

	return common.ErrticketWriteForbidden
}

