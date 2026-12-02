package common

import "errors"

var (
	ErrUnauthorized      = errors.New("unauthorized")
	ErrEmailTaken        = errors.New("email already taken")
	InvalidCredentials   = errors.New("invalid credentials")
	ErrUserNotFound      = errors.New("user not found")
	ErrProjectCodeExists = errors.New("project code already exists")
)
