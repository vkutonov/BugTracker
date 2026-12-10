package service

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/vkutonov/BugTracker/internal/core/domain"
)

func validateTicketFields(title, desc, steps string, priority domain.TicketPriority) error {
	fields := make(domain.TicketFieldError)

	checkText := func(name, value string, max int) {
		switch {
		case value == "":
			fields[name] = "field is required"
		case utf8.RuneCountInString(value) > max:
			fields[name] = "fields is too long"
		}
	}

	checkText("title", title, 200)
	checkText("description", desc, 5000)
	checkText("steps", steps, 5000)

	switch priority {
	case domain.High, domain.Medium, domain.Low:
	default:
		fields["priority"] = "choose Low, Medium, High"
	}

	if len(fields) > 0 {
		return fields
	}

	return nil
}

func validateTakeTicket(dead, basis string, now time.Time) (time.Time, string, error) {
	fields := make(domain.TicketFieldError)
	dead = strings.TrimSpace(dead)
	basis = strings.TrimSpace(basis)

	deadline, message := validateDeadline(dead, now)
	if message != "" {
		fields["deadline"] = message
	}

	switch {
	case basis == "":
		fields["planning_basis"] = "fields is required"
	case utf8.RuneCountInString(basis) > 100:
		fields["planning_basis"] = "use at most 100 characters"
	}

	if len(fields) > 0 {
		return time.Time{}, "", fields
	}

	return deadline, basis, nil
}

func validateDeadline(dead string, now time.Time) (time.Time, string) {

	dead = strings.TrimSpace(dead)
	if dead == "" {
		return time.Time{}, "fields is required"
	}

	deadline, err := time.ParseInLocation(time.DateOnly, dead, now.Location())
	if err != nil {
		return time.Time{}, "use YYYY-MM-DD"
	}

	y, m, d := now.Date()

	today := time.Date(y, m, d, 0, 0, 0, 0, now.Location())
	if deadline.Before(today) {
		return time.Time{}, "deadline cannot be in the past"
	}

	return deadline, ""
}
