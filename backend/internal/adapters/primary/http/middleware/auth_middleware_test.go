package middleware

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"control-financiero-backend/internal/adapters/secondary/security"
	"control-financiero-backend/internal/core/domain"
)

type stubRevocationStore struct {
	revokedJTI bool
	state      domain.UserAccessState
	err        error
}

func (s *stubRevocationStore) IsAccessTokenRevoked(_ context.Context, _ uuid.UUID) (bool, error) {
	if s.err != nil {
		return false, s.err
	}
	return s.revokedJTI, nil
}

func (s *stubRevocationStore) GetUserAccessState(_ context.Context, _ int32) (domain.UserAccessState, error) {
	if s.err != nil {
		return domain.UserAccessState{}, s.err
	}
	return s.state, nil
}

func TestAuthMiddlewareAndRequireRole(t *testing.T) {
	jwtMgr := security.NewJWTManager("0123456789abcdef0123456789abcdef", 15*time.Minute)
	memberTok, err := jwtMgr.GenerateAccess(2, domain.RoleMember)
	if err != nil {
		t.Fatalf("GenerateAccess: %v", err)
	}
	adminTok, err := jwtMgr.GenerateAccess(1, domain.RoleAdmin)
	if err != nil {
		t.Fatalf("GenerateAccess admin: %v", err)
	}

	okHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, ok := ClaimsFromContext(r.Context())
		if !ok || claims.UserID == 0 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	})

	// Sin header -> 401
	store := &stubRevocationStore{state: domain.UserAccessState{Activo: true}}
	mw := AuthMiddleware(jwtMgr, NewRevocationChecker(store))
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	mw(okHandler).ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("sin header: status = %d, esperado 401", rec.Code)
	}

	// Token válido + activo -> 200
	req = httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer "+memberTok)
	rec = httptest.NewRecorder()
	mw(okHandler).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("token válido: status = %d, esperado 200", rec.Code)
	}

	// Usuario desactivado -> 401
	store.state = domain.UserAccessState{Activo: false}
	req = httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer "+memberTok)
	rec = httptest.NewRecorder()
	mw(okHandler).ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("usuario inactivo: status = %d, esperado 401", rec.Code)
	}

	// Error de BD -> fail-closed 401
	store.err = errors.New("db down")
	req = httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer "+memberTok)
	rec = httptest.NewRecorder()
	mw(okHandler).ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("error de BD: status = %d, esperado 401", rec.Code)
	}

	// Usuario eliminado (sql.ErrNoRows) -> 401
	store.err = sql.ErrNoRows
	req = httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer "+memberTok)
	rec = httptest.NewRecorder()
	mw(okHandler).ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("usuario inexistente: status = %d, esperado 401", rec.Code)
	}

	// RequireRole(ADMIN): MIEMBRO -> 403, ADMIN -> 200
	store.err = nil
	store.state = domain.UserAccessState{Activo: true}
	adminOnly := mw(RequireRole(domain.RoleAdmin)(okHandler))

	req = httptest.NewRequest(http.MethodGet, "/admin", nil)
	req.Header.Set("Authorization", "Bearer "+memberTok)
	rec = httptest.NewRecorder()
	adminOnly.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("MIEMBRO en ruta ADMIN: status = %d, esperado 403", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/admin", nil)
	req.Header.Set("Authorization", "Bearer "+adminTok)
	rec = httptest.NewRecorder()
	adminOnly.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("ADMIN en ruta ADMIN: status = %d, esperado 200", rec.Code)
	}
}
