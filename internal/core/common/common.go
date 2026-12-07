package common

import "errors"

var (
	ErrUnauthorized         = errors.New("unauthorized")
	ErrEmailTaken           = errors.New("email already taken")
	InvalidCredentials      = errors.New("invalid credentials")
	ErrUserNotFound         = errors.New("user not found")
	ErrProjectCodeExists    = errors.New("project code already exists")
	ErrProjectNotFound      = errors.New("project not found")
	ErrProjectForbidden     = errors.New("only the project owner can edit the project")
	ErrInvalidticketInput   = errors.New("Invalid tocket input")
	ErrticketWriteForbidden = errors.New("dont enought rule")
	ErrticketNotFound       = errors.New("ticket not found")
)
