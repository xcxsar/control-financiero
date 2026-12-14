package httpapi

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"golang.org/x/crypto/bcrypt"

	"control-financiero-backend/internal/adapters/primary/http/dto"
	chimw "control-financiero-backend/internal/adapters/primary/http/middleware"
	"control-financiero-backend/internal/adapters/secondary/security"
	"control-financiero-backend/internal/core/domain"
	"control-financiero-backend/internal/core/ports"
	"control-financiero-backend/internal/core/services"
)

type memRepo struct {
	users         map[int32]domain.User
	tokens        map[string]domain.RefreshToken
	revokedJTIs   map[uuid.UUID]bool
	revokedBefore map[int32]time.Time
}

func newMemRepo() *memRepo {
	hash, _ := bcrypt.GenerateFromPassword([]byte("Admin#2026!"), bcrypt.MinCost)
	return &memRepo{
		users: map[int32]domain.User{
			1: {
				ID:               1,
				NombreCompleto:   "Mariana González",
				Correo:           "mariana@asociacion.org",
				PasswordHash:     string(hash),
				Rol:              domain.RoleAdmin,
				CuotaMensualBase: decimal.Zero,
				Activo:           true,
			},
		},
		tokens:        make(map[string]domain.RefreshToken),
		revokedJTIs:   make(map[uuid.UUID]bool),
		revokedBefore: make(map[int32]time.Time),
	}
}

func (m *memRepo) GetUserByEmail(_ context.Context, correo string) (domain.User, error) {
	for _, u := range m.users {
		if u.Correo == correo {
			return u, nil
		}
	}
	return domain.User{}, sql.ErrNoRows
}

func (m *memRepo) GetUserByMemberNumber(_ context.Context, num string) (domain.User, error) {
	for _, u := range m.users {
		if u.NumeroSocio != nil && *u.NumeroSocio == num {
			return u, nil
		}
	}
	return domain.User{}, sql.ErrNoRows
}

func (m *memRepo) GetUserByID(_ context.Context, id int32) (domain.User, error) {
	u, ok := m.users[id]
	if !ok {
		return domain.User{}, sql.ErrNoRows
	}
	return u, nil
}

func (m *memRepo) InsertRefreshToken(_ context.Context, userID int32, tokenHash string, familyID uuid.UUID, expiresAt time.Time) (domain.RefreshToken, error) {
	rt := domain.RefreshToken{ID: uuid.New(), UserID: userID, TokenHash: tokenHash, FamilyID: familyID, ExpiresAt: expiresAt}
	m.tokens[tokenHash] = rt
	return rt, nil
}

func (m *memRepo) GetRefreshTokenByHash(_ context.Context, tokenHash string) (domain.RefreshToken, error) {
	rt, ok := m.tokens[tokenHash]
	if !ok {
		return domain.RefreshToken{}, sql.ErrNoRows
	}
	return rt, nil
}

func (m *memRepo) RevokeRefreshToken(_ context.Context, tokenHash string) (int64, error) {
	rt, ok := m.tokens[tokenHash]
	if !ok || rt.Revoked {
		return 0, nil
	}
	now := time.Now()
	rt.Revoked = true
	rt.RevokedAt = &now
	m.tokens[tokenHash] = rt
	return 1, nil
}

func (m *memRepo) SetRefreshTokenReplacedBy(_ context.Context, id uuid.UUID, replacedBy uuid.UUID) error {
	for k, rt := range m.tokens {
		if rt.ID == id {
			rt.ReplacedBy = &replacedBy
			m.tokens[k] = rt
		}
	}
	return nil
}

func (m *memRepo) RevokeRefreshTokenFamily(_ context.Context, familyID uuid.UUID) error {
	now := time.Now()
	for k, rt := range m.tokens {
		if rt.FamilyID == familyID {
			rt.Revoked = true
			rt.RevokedAt = &now
			m.tokens[k] = rt
		}
	}
	return nil
}

func (m *memRepo) RevokeAllRefreshTokensByUser(_ context.Context, userID int32) error {
	now := time.Now()
	for k, rt := range m.tokens {
		if rt.UserID == userID {
			rt.Revoked = true
			rt.RevokedAt = &now
			m.tokens[k] = rt
		}
	}
	return nil
}

func (m *memRepo) RevokeAccessToken(_ context.Context, jti uuid.UUID, _ int32, _ time.Time) error {
	m.revokedJTIs[jti] = true
	return nil
}

func (m *memRepo) IsAccessTokenRevoked(_ context.Context, jti uuid.UUID) (bool, error) {
	return m.revokedJTIs[jti], nil
}

func (m *memRepo) RevokeAllUserAccessTokens(_ context.Context, userID int32) error {
	m.revokedBefore[userID] = time.Now()
	return nil
}

func (m *memRepo) GetUserAccessState(_ context.Context, userID int32) (domain.UserAccessState, error) {
	u, ok := m.users[userID]
	if !ok {
		return domain.UserAccessState{}, sql.ErrNoRows
	}
	st := domain.UserAccessState{Activo: u.Activo}
	if cut, ok := m.revokedBefore[userID]; ok {
		st.RevokedBefore = &cut
	}
	return st, nil
}

func (m *memRepo) ChangePassword(_ context.Context, userID int32, newHash string) (time.Time, error) {
	u := m.users[userID]
	u.PasswordHash = newHash
	m.users[userID] = u
	now := time.Now()
	m.revokedBefore[userID] = now
	_ = m.RevokeAllRefreshTokensByUser(context.Background(), userID)
	return now, nil
}

func (m *memRepo) CountRecentPasswordAttempts(_ context.Context, _ int32) (ports.RecentAttempts, error) {
	return ports.RecentAttempts{Oldest: time.Now()}, nil
}

func (m *memRepo) InsertPasswordAttempt(_ context.Context, _ int32) error { return nil }

type fastHasher struct{}

func (fastHasher) Hash(plain []byte) (string, error) {
	b, err := bcrypt.GenerateFromPassword(plain, bcrypt.MinCost)
	return string(b), err
}
func (fastHasher) Compare(hash string, plain []byte) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), plain)
}

func TestAuthHTTPRoutesEndToEnd(t *testing.T) {
	repo := newMemRepo()
	jwtMgr := security.NewJWTManager("0123456789abcdef0123456789abcdef", 15*time.Minute)
	authSvc := services.NewAuthService(repo, repo, repo, fastHasher{}, jwtMgr, 7*24*time.Hour)
	authSvc.SetPasswordChange(repo, repo)

	router := NewRouter(RouterOptions{
		Auth:           NewAuthHandler(authSvc, jwtMgr),
		JWT:            jwtMgr,
		Revocation:     chimw.NewRevocationChecker(repo),
		AllowedOrigins: []string{"http://localhost:5173"},
	})

	// 1. Healthz
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("/healthz status = %d", rec.Code)
	}

	// 2. Login inválido (401)
	body, _ := json.Marshal(dto.LoginRequest{Identifier: "mariana@asociacion.org", Password: "wrong"})
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body)))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("login malo: status = %d, esperado 401", rec.Code)
	}

	// 3. Login válido (200)
	body, _ = json.Marshal(dto.LoginRequest{Identifier: "mariana@asociacion.org", Password: "Admin#2026!"})
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("login válido: status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var loginResp dto.AuthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &loginResp); err != nil {
		t.Fatalf("unmarshal loginResp: %v", err)
	}

	// 4. GET /auth/me (200)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+loginResp.AccessToken)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("/auth/me: status = %d, body = %s", rec.Code, rec.Body.String())
	}

	// 5. POST /auth/refresh sin Bearer -> 401
	refBody, _ := json.Marshal(dto.RefreshRequest{RefreshToken: loginResp.RefreshToken})
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", bytes.NewReader(refBody)))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("/auth/refresh sin Bearer: status = %d, esperado 401", rec.Code)
	}

	// 6. POST /auth/refresh con Bearer -> 200
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", bytes.NewReader(refBody))
	req.Header.Set("Authorization", "Bearer "+loginResp.AccessToken)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("/auth/refresh válido: status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var pair2 domain.TokenPair
	_ = json.Unmarshal(rec.Body.Bytes(), &pair2)

	// Access token 1 quedó revocado en /refresh -> /auth/me con token 1 debe dar 401.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+loginResp.AccessToken)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("/auth/me con token 1 rotado: status = %d, esperado 401", rec.Code)
	}

	// 7. POST /auth/logout con token 2 -> 200, y luego /auth/me con token 2 -> 401
	outBody, _ := json.Marshal(dto.LogoutRequest{RefreshToken: pair2.RefreshToken})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", bytes.NewReader(outBody))
	req.Header.Set("Authorization", "Bearer "+pair2.AccessToken)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("/auth/logout: status = %d, body = %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+pair2.AccessToken)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("/auth/me tras logout: status = %d, esperado 401", rec.Code)
	}
}
