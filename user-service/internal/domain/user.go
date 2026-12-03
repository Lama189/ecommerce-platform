package domain

import (
	"strings"
	"time"
)

// Role represents a user's authorization role.
type Role string

const (
	RoleUser       Role = "USER"
	RoleAdmin      Role = "ADMIN"
	RoleSuperAdmin Role = "SUPER_ADMIN"
)

// ParseRole normalizes and validates a role string.
func ParseRole(raw string) (Role, error) {
	switch Role(strings.ToUpper(strings.TrimSpace(raw))) {
	case RoleUser:
		return RoleUser, nil
	case RoleAdmin:
		return RoleAdmin, nil
	case RoleSuperAdmin:
		return RoleSuperAdmin, nil
	default:
		return "", ErrInvalidRole
	}
}

// String returns the lowercase representation matching external API contracts.
func (r Role) String() string {
	return strings.ToLower(string(r))
}

// User represents a platform user account.
type User struct {
	ID        int64
	Fullname  string
	Email     string
	Username  string
	Password  string
	Role      Role
	Active    bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NormalizeEmail lowercases and trims the user's email address.
func (u *User) NormalizeEmail() {
	u.Email = strings.ToLower(strings.TrimSpace(u.Email))
}
