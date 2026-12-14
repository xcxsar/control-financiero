// Package ports define las interfaces que el núcleo de negocio requiere de
// los adaptadores secundarios (persistencia, seguridad y transacciones).
package ports

import (
	"context"
	"time"

	"github.com/google/uuid"

	"control-financiero-backend/internal/core/domain"
)

// UserStore define las consultas de usuarios requeridas por autenticación.
type UserStore interface {
	GetUserByEmail(ctx context.Context, correo string) (domain.User, error)
	GetUserByMemberNumber(ctx context.Context, numeroSocio string) (domain.User, error)
	GetUserByID(ctx context.Context, id int32) (domain.User, error)
}

// TokenStore define las operaciones sobre refresh_tokens.
type TokenStore interface {
	InsertRefreshToken(ctx context.Context, userID int32, tokenHash string, familyID uuid.UUID, expiresAt time.Time) (domain.RefreshToken, error)
	GetRefreshTokenByHash(ctx context.Context, tokenHash string) (domain.RefreshToken, error)
	// RevokeRefreshToken marca revoked = TRUE solo si estaba en FALSE y devuelve
	// el número de filas afectadas para detectar carreras de rotación doble.
	RevokeRefreshToken(ctx context.Context, tokenHash string) (int64, error)
	SetRefreshTokenReplacedBy(ctx context.Context, id uuid.UUID, replacedBy uuid.UUID) error
	RevokeRefreshTokenFamily(ctx context.Context, familyID uuid.UUID) error
	RevokeAllRefreshTokensByUser(ctx context.Context, userID int32) error
}

// RevocationStore gestiona la denylist de access tokens y el corte global.
type RevocationStore interface {
	RevokeAccessToken(ctx context.Context, jti uuid.UUID, userID int32, expiresAt time.Time) error
	IsAccessTokenRevoked(ctx context.Context, jti uuid.UUID) (bool, error)
	RevokeAllUserAccessTokens(ctx context.Context, userID int32) error
	// GetUserAccessState devuelve el estado activo y corte global del usuario,
	// o sql.ErrNoRows si el usuario no existe.
	GetUserAccessState(ctx context.Context, userID int32) (domain.UserAccessState, error)
}

// RecentAttempts resume los intentos recientes de cambio de contraseña.
type RecentAttempts struct {
	Attempts int32
	Oldest   time.Time
}

// PasswordAttemptStore registra intentos fallidos de contraseña actual.
type PasswordAttemptStore interface {
	CountRecentPasswordAttempts(ctx context.Context, userID int32) (RecentAttempts, error)
	InsertPasswordAttempt(ctx context.Context, userID int32) error
}

// RecentLoginAttempts resume los conteos deslizantes de login_attempts.
type RecentLoginAttempts struct {
	PairAttempts    int32
	PairOldest      time.Time
	AccountAttempts int32
	AccountOldest   time.Time
	IPAttempts      int32
	IPOldest        time.Time
}

// LoginAttemptStore registra y consulta los intentos fallidos de login.
type LoginAttemptStore interface {
	InsertLoginAttempt(ctx context.Context, accountKey, ip string) (uuid.UUID, error)
	CountRecentLoginAttempts(ctx context.Context, accountKey, ip string, excludeID uuid.UUID) (RecentLoginAttempts, error)
	DeleteLoginAttempt(ctx context.Context, id uuid.UUID) error
	ClearLoginAttempts(ctx context.Context, accountKey string) error
}

// PasswordChangeTx actualiza la contraseña y cierra todas las sesiones previas
// en una sola transacción ACID, devolviendo el instante del corte global.
type PasswordChangeTx interface {
	ChangePassword(ctx context.Context, userID int32, newHash string) (time.Time, error)
}

// PasswordHasher encapsula el algoritmo de hash seguro de contraseñas.
type PasswordHasher interface {
	Hash(plain []byte) (string, error)
	Compare(hash string, plain []byte) error
}

// TokenManager firma y verifica Access Tokens JWT.
type TokenManager interface {
	GenerateAccess(userID int32, role domain.Role) (string, error)
	ParseAccess(token string) (*domain.AccessClaims, error)
	ParseAccessAllowExpired(token string) (*domain.AccessClaims, error)
	TTL() time.Duration
}
