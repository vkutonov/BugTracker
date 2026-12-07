package common

import "errors"

var (
	ErrUnauthorized             = errors.New("unauthorized")
	ErrEmailTaken               = errors.New("email already taken")
	InvalidCredentials          = errors.New("invalid credentials")
	ErrUserNotFound             = errors.New("user not found")
	ErrProjectCodeExists        = errors.New("project code already exists")
	ErrProjectNotFound          = errors.New("project not found")
	ErrProjectForbidden         = errors.New("only the project owner can edit the project")
	ErrJoinRequestExists        = errors.New("join request already exists")
	ErrAlreadyProjectMember     = errors.New("already member in this project")
	ErrInvalidMembershipRole    = errors.New("role must be Developer or Tester")
	ErrJoinRequestNotFound      = errors.New("join request not found")
	ErrJoinRequestNotPending    = errors.New("join request is no longer pending")
	ErrMembershipNotFound       = errors.New("membership not found")
	ErrOwnerMembershipProtected = errors.New("the owner membership cannot be changed or removed")
	ErrInvalidticketInput       = errors.New("Invalid tocket input")
	ErrticketWriteForbidden     = errors.New("dont enought rule")
	ErrticketNotFound           = errors.New("ticket not found")
)
