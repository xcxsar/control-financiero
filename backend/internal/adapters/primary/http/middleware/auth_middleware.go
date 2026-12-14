package middleware

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"control-financiero-backend/internal/core/domain"
)

type contextKey int

const claimsKey contextKey = iota

// ErrMissingToken indica que falta la cabecera Authorization: Bearer.
var ErrMissingToken = errors.New("middleware: token ausente")

// JWTValidator parsea y valida Access Tokens.
type JWTValidator interface {
	ParseAccess(token string) (*domain.AccessClaims, error)
}

// TokenRevocation verifica si un token fue revocado o la cuenta fue desactivada.
type TokenRevocation interface {
	IsRevoked(ctx context.Context, claims *domain.AccessClaims) (bool, error)
}

// AuthMiddleware exige un Access Token válido, verifica que no esté revocado
// (denylist, corte global y estado activo del usuario) de forma fail-closed y
// deposita los claims en el contexto.
func AuthMiddleware(validator JWTValidator, revocation TokenRevocation) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, err := ClaimsFromRequest(r, validator)
			if err != nil {
				writeJSONError(w, http.StatusUnauthorized, "no autorizado")
				return
			}
			if revocation != nil {
				revoked, err := revocation.IsRevoked(r.Context(), claims)
				if err != nil || revoked {
					writeJSONError(w, http.StatusUnauthorized, "no autorizado")
					return
				}
			}
			ctx := context.WithValue(r.Context(), claimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRole restringe el acceso a los roles especificados (403 Forbidden si
// el usuario autenticado no tiene el rol requerido).
func RequireRole(allowed ...domain.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := ClaimsFromContext(r.Context())
			if !ok {
				writeJSONError(w, http.StatusUnauthorized, "no autorizado")
				return
			}
			if !slices.Contains(allowed, claims.Role) {
				writeJSONError(w, http.StatusForbidden, "no tienes permisos para realizar esta acción")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// ClaimsFromRequest extrae y valida el Bearer token del encabezado Authorization.
func ClaimsFromRequest(r *http.Request, validator JWTValidator) (*domain.AccessClaims, error) {
	header := r.Header.Get("Authorization")
	if header == "" {
		return nil, ErrMissingToken
	}
	token, ok := strings.CutPrefix(header, "Bearer ")
	if !ok || token == "" {
		return nil, ErrMissingToken
	}
	return validator.ParseAccess(token)
}

// ClaimsFromContext recupera los AccessClaims inyectados por AuthMiddleware.
func ClaimsFromContext(ctx context.Context) (*domain.AccessClaims, bool) {
	claims, ok := ctx.Value(claimsKey).(*domain.AccessClaims)
	return claims, ok
}

// WithClaimsContext inyecta claims en un contexto (útil en tests de handlers).
func WithClaimsContext(ctx context.Context, claims *domain.AccessClaims) context.Context {
	return context.WithValue(ctx, claimsKey, claims)
}

// RevocationStore define las consultas requeridas por RevocationChecker.
type RevocationStore interface {
	IsAccessTokenRevoked(ctx context.Context, jti uuid.UUID) (bool, error)
	GetUserAccessState(ctx context.Context, userID int32) (domain.UserAccessState, error)
}

// RevocationChecker evalúa revocación individual por jti, existencia/estado
// activo del usuario y corte global revoked_before.
type RevocationChecker struct {
	store RevocationStore
}

// NewRevocationChecker crea un RevocationChecker.
func NewRevocationChecker(store RevocationStore) *RevocationChecker {
	return &RevocationChecker{store: store}
}

// IsRevoked devuelve true si el token debe rechazarse.
func (c *RevocationChecker) IsRevoked(ctx context.Context, claims *domain.AccessClaims) (bool, error) {
	jti, err := uuid.Parse(claims.JTI)
	if err != nil {
		return true, nil
	}
	revoked, err := c.store.IsAccessTokenRevoked(ctx, jti)
	if err != nil {
		return false, err
	}
	if revoked {
		return true, nil
	}

	state, err := c.store.GetUserAccessState(ctx, claims.UserID)
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	if !state.Activo {
		return true, nil
	}
	if state.RevokedBefore == nil {
		return false, nil
	}
	// iat tiene precisión de segundos (JWT NumericDate); fail-closed en el mismo segundo.
	if !claims.IssuedAt.After(state.RevokedBefore.Truncate(time.Second)) {
		return true, nil
	}
	return false, nil
}

func writeJSONError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_, _ = w.Write([]byte(`{"error":"` + msg + `"}`))
}
