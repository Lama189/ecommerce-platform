package jwt

import "errors"

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrTokenExpired = errors.New("token has expired")
	ErrKeyNotFound  = errors.New("signing key not found")
)
