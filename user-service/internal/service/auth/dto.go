package auth

// TokenResponse represents the JWT response returned on login and refresh.
type TokenResponse struct {
	Token     string `json:"token"`
	ExpiresIn int64  `json:"expiresIn"`
}
