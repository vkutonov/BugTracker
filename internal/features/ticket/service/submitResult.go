package service

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func (s *TicketService) SubmitFixResult(
	ctx context.Context,
	userID, ticketID uuid.UUID,
	desc, release string,
	links []string,
) (*domain.FixResult, error) {
	desc = strings.TrimSpace(desc)
	release = strings.TrimSpace(release)

	fields := make(domain.TicketFieldError)
	if desc == "" || utf8.RuneCountInString(desc) > 1000 {
		fields["description"] = "description must be 1 to 1000 characters"
	}
	if release == "" || utf8.RuneCountInString(release) > 100 {
		fields["release"] = "release must be 1 to 100 characters"
	}

	cleanLinks := make([]string, 0, len(links))
	if len(links) == 0 {
		fields["links"] = "provide at least one commit or merge request link"
	}
	for _, raw := range links {
		link := strings.TrimSpace(raw)
		u, err := url.ParseRequestURI(link)
		if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") {
			fields["links"] = "each link must be a valid HTTP or HTTPs URL"
			break
		}
		cleanLinks = append(cleanLinks, link)
	}

	if len(fields) > 0 {
		return nil, fields
	}

	result, err := domain.NewFixResult(ticketID, userID, 0, desc, release, cleanLinks)
	if err != nil {
		return nil, err
	}
	saved, err := s.ticketRepository.SubmitFixResult(ctx, result)
	if err != nil {
		return nil, err
	}
	if saved {
		return result, nil
	}

	ticket, err := s.TicketDetails(ctx, ticketID, userID)
	if errors.Is(err, common.ErrProjectNotFound) {
		return nil, common.ErrTicketWriteForbidden
	}
	if err != nil {
		return nil, err
	}
	if ticket.AssignedId == nil || *ticket.AssignedId != userID {
		return nil, common.ErrTicketWriteForbidden
	}
	return nil, common.ErrTicketStateConflict

}
