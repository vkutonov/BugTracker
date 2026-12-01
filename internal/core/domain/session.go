package domain

import (
	"time"

	"github.com/google/uuid"
)

type Session struct {
	id        uuid.UUID
	tokenHash string
	userID    uuid.UUID
	expiresAt time.Duration
}
