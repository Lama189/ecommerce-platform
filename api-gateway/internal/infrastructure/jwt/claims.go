package jwt

import "github.com/golang-jwt/jwt/v5"

type UserClaims struct {
	UserID int64    `json:"id"`
	Roles  []string `json:"roles"`
	jwt.RegisteredClaims
}
