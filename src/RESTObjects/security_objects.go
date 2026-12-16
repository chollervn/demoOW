package restobjects

import "errors"

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidToken       = errors.New("invalid token")
	ErrExpiredToken       = errors.New("expired token")
)

type WebTokenRequest struct {
	UserID   string `json:"userId"`
	Password string `json:"password"`
}

type WebTokenResult struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
	Username    string `json:"username"`
}

type UserInfo struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	UserRole string `json:"userRole"`
}

type ErrorResponse struct {
	Code        int    `json:"ErrorCode"`
	Details     string `json:"ErrorDetails"`
	Description string `json:"ErrorDescription"`
}
