// Package dto define los Data Transfer Objects JSON de la API REST.
package dto

import "control-financiero-backend/internal/core/domain"

// LoginRequest es el cuerpo de POST /api/v1/auth/login.
// Identifier acepta correo electrónico o numero_socio.
type LoginRequest struct {
	Identifier string `json:"identifier"`
	Password   string `json:"password"`
}

// RefreshRequest es el cuerpo de POST /api/v1/auth/refresh.
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// LogoutRequest es el cuerpo de POST /api/v1/auth/logout.
type LogoutRequest struct {
	RefreshToken string `json:"refresh_token"`
	AllSessions  bool   `json:"all_sessions,omitempty"`
}

// ChangePasswordRequest es el cuerpo de POST /api/v1/auth/password/change.
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

// AuthResponse es la respuesta de POST /api/v1/auth/login.
type AuthResponse struct {
	AccessToken  string              `json:"access_token"`
	RefreshToken string              `json:"refresh_token"`
	ExpiresIn    int64               `json:"expires_in"`
	User         *domain.UserProfile `json:"user"`
}

// PasswordChangedResponse es la respuesta de POST /api/v1/auth/password/change.
type PasswordChangedResponse struct {
	Message string `json:"message"`
	domain.TokenPair
}

// MessageResponse es una respuesta simple de confirmación.
type MessageResponse struct {
	Message string `json:"message"`
}

// ErrorResponse es el formato estándar de error JSON.
type ErrorResponse struct {
	Error string `json:"error"`
}
