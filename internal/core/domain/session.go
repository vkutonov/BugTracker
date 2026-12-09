package domain

import (
	"time"

	"github.com/google/uuid"
)

type Session struct {
	ID        uuid.UUID
	TokenHash string
	UserID    uuid.UUID
	ExpiresAt time.Time
}

type AuthTokens struct {
	AccessToken      string
	RefreshToken     string
	RefreshExpiresAt time.Time
}
