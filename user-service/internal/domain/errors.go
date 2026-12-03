package domain

import (
	"errors"
	"fmt"
)

// Base errors
var (
	ErrNotFound      = errors.New("not found")
	ErrAlreadyExists = errors.New("already exists")
	ErrConflict      = errors.New("conflict")
	ErrInvalidInput  = errors.New("invalid input")
	ErrForbidden     = errors.New("permission denied")
	ErrUnauthorized  = errors.New("unauthorized")
)

// User and Auth errors
var (
	ErrUserNotFound       = fmt.Errorf("%w: user not found", ErrNotFound)
	ErrUserAlreadyExists  = fmt.Errorf("%w: user already exists", ErrAlreadyExists)
	ErrInvalidCredentials = fmt.Errorf("%w: invalid username or password", ErrUnauthorized)
	ErrUserInactive       = fmt.Errorf("%w: user account is inactive", ErrForbidden)
	ErrInvalidToken       = fmt.Errorf("%w: invalid or expired token", ErrUnauthorized)
	ErrInvalidRole        = fmt.Errorf("%w: invalid role", ErrInvalidInput)
	ErrInvalidAuthHeader  = fmt.Errorf("%w: invalid authorization header", ErrUnauthorized)
)
