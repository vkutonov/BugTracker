package domain

import "time"

type TicketAttempt struct {
	FixResult
	AuthoName string
	Review    *AttemptReview
}

type AttemptReview struct {
	Kind       string
	Text       *string
	AuthorName string
	CreatedAt  time.Time
}

type TicketDetailsWithHistory struct {
	TicketDetails
	Attempts []TicketAttempt
}
