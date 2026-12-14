// Package domain define las entidades, roles y errores del núcleo de negocio,
// independientes de HTTP, PostgreSQL y las librerías de seguridad.
package domain

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Role identifica los privilegios del usuario dentro de la asociación.
type Role string

const (
	RoleAdmin  Role = "ADMIN"
	RoleMember Role = "MIEMBRO"
)

// Valid indica si el rol pertenece a los valores admitidos por rol_usuario.
func (r Role) Valid() bool {
	return r == RoleAdmin || r == RoleMember
}

// Errores del caso de uso de autenticación y control de acceso.
var (
	// ErrInvalidCredentials indica identificador inexistente o contraseña incorrecta.
	ErrInvalidCredentials = errors.New("auth: credenciales inválidas")
	// ErrAccountDisabled indica que la cuenta existe y la contraseña coincide,
	// pero fue desactivada por un administrador (activo = FALSE).
	ErrAccountDisabled = errors.New("auth: cuenta desactivada")
	// ErrInvalidRefresh indica que el refresh token no existe, pertenece a otro
	// usuario o ya expiró.
	ErrInvalidRefresh = errors.New("auth: refresh token inválido")
	// ErrRefreshReuse indica reutilización de un refresh token revocado; toda la
	// familia de sesiones queda revocada.
	ErrRefreshReuse = errors.New("auth: refresh token reutilizado; familia revocada")
	// ErrWrongPassword indica que la contraseña actual no coincide al cambiarla.
	// Es distinto de ErrInvalidCredentials para no confundir al cliente con 401.
	ErrWrongPassword = errors.New("auth: la contraseña actual es incorrecta")
	// ErrForbidden indica falta de privilegios o acceso a un recurso ajeno.
	ErrForbidden = errors.New("auth: acceso denegado")
	// ErrNotFound indica que el recurso solicitado no existe.
	ErrNotFound = errors.New("recurso no encontrado")
)

// ValidationError representa un error de validación de entrada apto para 400.
type ValidationError struct {
	Msg string
}

func (e *ValidationError) Error() string { return e.Msg }

// NewValidationError construye un ValidationError.
func NewValidationError(msg string) error { return &ValidationError{Msg: msg} }

// RateLimitError indica demasiados intentos recientes (429).
type RateLimitError struct {
	Msg     string
	RetryAt time.Time
}

func (e *RateLimitError) Error() string { return e.Msg }

// LoginAccountKey genera la clave de conteo de intentos para una cuenta existente.
func LoginAccountKey(userID int32) string { return fmt.Sprintf("user:%d", userID) }

// LoginIdentifierKey genera la clave de conteo para un identificador inexistente.
func LoginIdentifierKey(identifier string) string { return "id:" + identifier }

// User modela un registro de la tabla usuarios.
type User struct {
	ID               int32
	NumeroSocio      *string
	NombreCompleto   string
	Correo           string
	PasswordHash     string
	Rol              Role
	CuotaMensualBase decimal.Decimal
	Activo           bool
	FechaRegistro    time.Time
}

// UserProfile es el perfil devuelto en /auth/login y /auth/me (sin password_hash).
type UserProfile struct {
	ID               int32           `json:"id_usuario"`
	NumeroSocio      *string         `json:"numero_socio"`
	NombreCompleto   string          `json:"nombre_completo"`
	Correo           string          `json:"correo"`
	Rol              Role            `json:"rol"`
	CuotaMensualBase decimal.Decimal `json:"cuota_mensual_base"`
	Activo           bool            `json:"activo"`
	FechaRegistro    time.Time       `json:"fecha_registro"`
}

// ProfileFromUser construye la proyección segura del usuario.
func ProfileFromUser(u User) UserProfile {
	return UserProfile{
		ID:               u.ID,
		NumeroSocio:      u.NumeroSocio,
		NombreCompleto:   u.NombreCompleto,
		Correo:           u.Correo,
		Rol:              u.Rol,
		CuotaMensualBase: u.CuotaMensualBase,
		Activo:           u.Activo,
		FechaRegistro:    u.FechaRegistro,
	}
}

// RefreshToken modela un registro de refresh_tokens.
type RefreshToken struct {
	ID         uuid.UUID
	UserID     int32
	TokenHash  string
	FamilyID   uuid.UUID
	ReplacedBy *uuid.UUID
	Revoked    bool
	RevokedAt  *time.Time
	ExpiresAt  time.Time
	CreatedAt  time.Time
}

// UserAccessState contiene el estado de acceso del usuario para el middleware.
type UserAccessState struct {
	Activo        bool
	RevokedBefore *time.Time
}

// TokenPair es la respuesta estándar de login, refresh y password/change.
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresInSec int64  `json:"expires_in"`
}

// AccessClaims contiene los claims validados de un Access Token.
type AccessClaims struct {
	UserID    int32
	Role      Role
	JTI       string
	IssuedAt  time.Time
	ExpiresAt time.Time
}
