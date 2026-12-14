package services

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"golang.org/x/crypto/bcrypt"

	"control-financiero-backend/internal/adapters/secondary/security"
	"control-financiero-backend/internal/core/domain"
	"control-financiero-backend/internal/core/ports"
)

type fakeHasher struct {
	compareCalls int
}

func (h *fakeHasher) Hash(plain []byte) (string, error) {
	b, err := bcrypt.GenerateFromPassword(plain, bcrypt.MinCost)
	return string(b), err
}

func (h *fakeHasher) Compare(hash string, plain []byte) error {
	h.compareCalls++
	return bcrypt.CompareHashAndPassword([]byte(hash), plain)
}

type fakeAuthStore struct {
	usersByID        map[int32]domain.User
	tokensByHash     map[string]domain.RefreshToken
	revokedJTIs      map[uuid.UUID]bool
	revokedBefore    map[int32]time.Time
	loginAttempts    map[uuid.UUID]fakeAttempt
	passwordAttempts map[int32][]time.Time
	now              time.Time
}

type fakeAttempt struct {
	accountKey string
	ip         string
	createdAt  time.Time
	clearedAt  *time.Time
}

func newFakeAuthStore() *fakeAuthStore {
	return &fakeAuthStore{
		usersByID:        make(map[int32]domain.User),
		tokensByHash:     make(map[string]domain.RefreshToken),
		revokedJTIs:      make(map[uuid.UUID]bool),
		revokedBefore:    make(map[int32]time.Time),
		loginAttempts:    make(map[uuid.UUID]fakeAttempt),
		passwordAttempts: make(map[int32][]time.Time),
		now:              time.Now(),
	}
}

func (s *fakeAuthStore) GetUserByEmail(_ context.Context, correo string) (domain.User, error) {
	for _, u := range s.usersByID {
		if u.Correo == correo {
			return u, nil
		}
	}
	return domain.User{}, sql.ErrNoRows
}

func (s *fakeAuthStore) GetUserByMemberNumber(_ context.Context, num string) (domain.User, error) {
	for _, u := range s.usersByID {
		if u.NumeroSocio != nil && *u.NumeroSocio == num {
			return u, nil
		}
	}
	return domain.User{}, sql.ErrNoRows
}

func (s *fakeAuthStore) GetUserByID(_ context.Context, id int32) (domain.User, error) {
	u, ok := s.usersByID[id]
	if !ok {
		return domain.User{}, sql.ErrNoRows
	}
	return u, nil
}

func (s *fakeAuthStore) InsertRefreshToken(_ context.Context, userID int32, tokenHash string, familyID uuid.UUID, expiresAt time.Time) (domain.RefreshToken, error) {
	rt := domain.RefreshToken{
		ID:        uuid.New(),
		UserID:    userID,
		TokenHash: tokenHash,
		FamilyID:  familyID,
		ExpiresAt: expiresAt,
		CreatedAt: s.now,
	}
	s.tokensByHash[tokenHash] = rt
	return rt, nil
}

func (s *fakeAuthStore) GetRefreshTokenByHash(_ context.Context, tokenHash string) (domain.RefreshToken, error) {
	rt, ok := s.tokensByHash[tokenHash]
	if !ok {
		return domain.RefreshToken{}, sql.ErrNoRows
	}
	return rt, nil
}

func (s *fakeAuthStore) RevokeRefreshToken(_ context.Context, tokenHash string) (int64, error) {
	rt, ok := s.tokensByHash[tokenHash]
	if !ok || rt.Revoked {
		return 0, nil
	}
	now := s.now
	rt.Revoked = true
	rt.RevokedAt = &now
	s.tokensByHash[tokenHash] = rt
	return 1, nil
}

func (s *fakeAuthStore) SetRefreshTokenReplacedBy(_ context.Context, id uuid.UUID, replacedBy uuid.UUID) error {
	for k, rt := range s.tokensByHash {
		if rt.ID == id {
			rt.ReplacedBy = &replacedBy
			s.tokensByHash[k] = rt
		}
	}
	return nil
}

func (s *fakeAuthStore) RevokeRefreshTokenFamily(_ context.Context, familyID uuid.UUID) error {
	now := s.now
	for k, rt := range s.tokensByHash {
		if rt.FamilyID == familyID && !rt.Revoked {
			rt.Revoked = true
			rt.RevokedAt = &now
			s.tokensByHash[k] = rt
		}
	}
	return nil
}

func (s *fakeAuthStore) RevokeAllRefreshTokensByUser(_ context.Context, userID int32) error {
	now := s.now
	for k, rt := range s.tokensByHash {
		if rt.UserID == userID && !rt.Revoked {
			rt.Revoked = true
			rt.RevokedAt = &now
			s.tokensByHash[k] = rt
		}
	}
	return nil
}

func (s *fakeAuthStore) RevokeAccessToken(_ context.Context, jti uuid.UUID, _ int32, _ time.Time) error {
	s.revokedJTIs[jti] = true
	return nil
}

func (s *fakeAuthStore) IsAccessTokenRevoked(_ context.Context, jti uuid.UUID) (bool, error) {
	return s.revokedJTIs[jti], nil
}

func (s *fakeAuthStore) RevokeAllUserAccessTokens(_ context.Context, userID int32) error {
	s.revokedBefore[userID] = s.now
	return nil
}

func (s *fakeAuthStore) GetUserAccessState(_ context.Context, userID int32) (domain.UserAccessState, error) {
	u, ok := s.usersByID[userID]
	if !ok {
		return domain.UserAccessState{}, sql.ErrNoRows
	}
	state := domain.UserAccessState{Activo: u.Activo}
	if cut, ok := s.revokedBefore[userID]; ok {
		state.RevokedBefore = &cut
	}
	return state, nil
}

func (s *fakeAuthStore) InsertLoginAttempt(_ context.Context, accountKey, ip string) (uuid.UUID, error) {
	id := uuid.New()
	s.loginAttempts[id] = fakeAttempt{accountKey: accountKey, ip: ip, createdAt: s.now}
	return id, nil
}

func (s *fakeAuthStore) CountRecentLoginAttempts(_ context.Context, accountKey, ip string, excludeID uuid.UUID) (ports.RecentLoginAttempts, error) {
	cutoff := s.now.Add(-loginAttemptWindow)
	out := ports.RecentLoginAttempts{
		PairOldest:    s.now,
		AccountOldest: s.now,
		IPOldest:      s.now,
	}
	for id, a := range s.loginAttempts {
		if id == excludeID || !a.createdAt.After(cutoff) {
			continue
		}
		if a.accountKey == accountKey && a.ip == ip && a.clearedAt == nil {
			out.PairAttempts++
			if a.createdAt.Before(out.PairOldest) {
				out.PairOldest = a.createdAt
			}
		}
		if a.accountKey == accountKey && a.clearedAt == nil {
			out.AccountAttempts++
			if a.createdAt.Before(out.AccountOldest) {
				out.AccountOldest = a.createdAt
			}
		}
		if a.ip == ip {
			out.IPAttempts++
			if a.createdAt.Before(out.IPOldest) {
				out.IPOldest = a.createdAt
			}
		}
	}
	return out, nil
}

func (s *fakeAuthStore) DeleteLoginAttempt(_ context.Context, id uuid.UUID) error {
	delete(s.loginAttempts, id)
	return nil
}

func (s *fakeAuthStore) ClearLoginAttempts(_ context.Context, accountKey string) error {
	now := s.now
	for id, a := range s.loginAttempts {
		if a.accountKey == accountKey && a.clearedAt == nil {
			a.clearedAt = &now
			s.loginAttempts[id] = a
		}
	}
	return nil
}

func (s *fakeAuthStore) CountRecentPasswordAttempts(_ context.Context, userID int32) (ports.RecentAttempts, error) {
	cutoff := s.now.Add(-time.Hour)
	out := ports.RecentAttempts{Oldest: s.now}
	for _, ts := range s.passwordAttempts[userID] {
		if ts.After(cutoff) {
			out.Attempts++
			if ts.Before(out.Oldest) {
				out.Oldest = ts
			}
		}
	}
	return out, nil
}

func (s *fakeAuthStore) InsertPasswordAttempt(_ context.Context, userID int32) error {
	s.passwordAttempts[userID] = append(s.passwordAttempts[userID], s.now)
	return nil
}

func (s *fakeAuthStore) ChangePassword(_ context.Context, userID int32, newHash string) (time.Time, error) {
	u, ok := s.usersByID[userID]
	if !ok {
		return time.Time{}, domain.ErrNotFound
	}
	u.PasswordHash = newHash
	s.usersByID[userID] = u
	s.revokedBefore[userID] = s.now
	_ = s.RevokeAllRefreshTokensByUser(context.Background(), userID)
	return s.now, nil
}

func setupAuthTest(t *testing.T) (*AuthService, *fakeAuthStore, *security.JWTManager, *fakeHasher) {
	t.Helper()
	store := newFakeAuthStore()
	hasher := &fakeHasher{}
	jwtMgr := security.NewJWTManager("0123456789abcdef0123456789abcdef", 15*time.Minute)

	adminHash, _ := hasher.Hash([]byte("Admin#2026!"))
	memberHash, _ := hasher.Hash([]byte("Socio#2026!"))
	socio := "0004"

	store.usersByID[1] = domain.User{
		ID:               1,
		NombreCompleto:   "Mariana Admin",
		Correo:           "admin@asociacion.org",
		PasswordHash:     adminHash,
		Rol:              domain.RoleAdmin,
		CuotaMensualBase: decimal.Zero,
		Activo:           true,
	}
	store.usersByID[2] = domain.User{
		ID:               2,
		NumeroSocio:      &socio,
		NombreCompleto:   "Carlos Socio",
		Correo:           "carlos@asociacion.org",
		PasswordHash:     memberHash,
		Rol:              domain.RoleMember,
		CuotaMensualBase: decimal.NewFromInt(500),
		Activo:           true,
	}

	svc := NewAuthService(store, store, store, hasher, jwtMgr, 7*24*time.Hour)
	svc.SetLoginAttempts(store)
	svc.SetPasswordChange(store, store)
	svc.now = func() time.Time { return store.now }
	svc.sleep = func(time.Duration) {}
	return svc, store, jwtMgr, hasher
}

func TestLoginByEmailAndMemberNumber(t *testing.T) {
	svc, _, jwtMgr, hasher := setupAuthTest(t)
	ctx := context.Background()

	pair, profile, err := svc.Login(ctx, "ADMIN@asociacion.org", "Admin#2026!", "192.0.2.1")
	if err != nil {
		t.Fatalf("Login email: %v", err)
	}
	if profile.Rol != domain.RoleAdmin || pair.AccessToken == "" || pair.RefreshToken == "" {
		t.Fatalf("respuesta inesperada: %+v %+v", pair, profile)
	}
	claims, err := jwtMgr.ParseAccess(pair.AccessToken)
	if err != nil || claims.UserID != 1 || claims.Role != domain.RoleAdmin {
		t.Fatalf("claims inválidos: %+v err=%v", claims, err)
	}

	pair2, profile2, err := svc.Login(ctx, "0004", "Socio#2026!", "192.0.2.2")
	if err != nil {
		t.Fatalf("Login numero_socio: %v", err)
	}
	if profile2.ID != 2 || profile2.Rol != domain.RoleMember || pair2.AccessToken == "" {
		t.Fatalf("respuesta socio inesperada: %+v", profile2)
	}

	// Usuario inexistente debe ejecutar Compare contra dummyHash para mitigar timing attack.
	before := hasher.compareCalls
	_, _, err = svc.Login(ctx, "noexiste@asociacion.org", "cualquiera", "192.0.2.3")
	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("esperado ErrInvalidCredentials, got %v", err)
	}
	if hasher.compareCalls != before+1 {
		t.Errorf("esperado Compare contra dummyHash en usuario inexistente")
	}
}

func TestLoginDisabledAccountAndRateLimit(t *testing.T) {
	svc, store, _, _ := setupAuthTest(t)
	ctx := context.Background()

	u := store.usersByID[2]
	u.Activo = false
	store.usersByID[2] = u

	// Contraseña incorrecta en cuenta desactivada -> ErrInvalidCredentials (sin filtrar estado)
	_, _, err := svc.Login(ctx, "0004", "mala", "192.0.2.10")
	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("esperado ErrInvalidCredentials, got %v", err)
	}
	// Contraseña correcta en cuenta desactivada -> ErrAccountDisabled
	_, _, err = svc.Login(ctx, "0004", "Socio#2026!", "192.0.2.10")
	if !errors.Is(err, domain.ErrAccountDisabled) {
		t.Fatalf("esperado ErrAccountDisabled, got %v", err)
	}

	// 5 fallos seguidos en cuenta activa disparan RateLimitError en el 6to intento.
	for i := 0; i < 5; i++ {
		_, _, err = svc.Login(ctx, "admin@asociacion.org", "incorrecta", "192.0.2.50")
		if !errors.Is(err, domain.ErrInvalidCredentials) {
			t.Fatalf("intento %d: esperado ErrInvalidCredentials, got %v", i+1, err)
		}
	}
	_, _, err = svc.Login(ctx, "admin@asociacion.org", "Admin#2026!", "192.0.2.50")
	var rateErr *domain.RateLimitError
	if !errors.As(err, &rateErr) {
		t.Fatalf("esperado *domain.RateLimitError, got %v", err)
	}
}

func TestRefreshRotationAndReuseDetection(t *testing.T) {
	svc, store, jwtMgr, _ := setupAuthTest(t)
	ctx := context.Background()

	pair1, _, err := svc.Login(ctx, "admin@asociacion.org", "Admin#2026!", "192.0.2.1")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	claims1, _ := jwtMgr.ParseAccessAllowExpired(pair1.AccessToken)

	// Rotación válida
	pair2, err := svc.Refresh(ctx, pair1.RefreshToken, claims1)
	if err != nil {
		t.Fatalf("Refresh válido: %v", err)
	}
	if pair2.RefreshToken == pair1.RefreshToken || pair2.AccessToken == "" {
		t.Fatal("se esperaba un par de tokens nuevo")
	}
	// El jti anterior vigente debe haber entrado a la denylist.
	if !store.revokedJTIs[uuid.MustParse(claims1.JTI)] {
		t.Error("se esperaba que el access token previo vigente fuera revocado")
	}

	// Reutilizar pair1.RefreshToken -> robo detectado, revoca familia completa (incluyendo pair2).
	_, err = svc.Refresh(ctx, pair1.RefreshToken, claims1)
	if !errors.Is(err, domain.ErrRefreshReuse) {
		t.Fatalf("esperado ErrRefreshReuse, got %v", err)
	}

	claims2, _ := jwtMgr.ParseAccessAllowExpired(pair2.AccessToken)
	_, err = svc.Refresh(ctx, pair2.RefreshToken, claims2)
	if !errors.Is(err, domain.ErrRefreshReuse) {
		t.Fatalf("esperado ErrRefreshReuse tras revocación de familia, got %v", err)
	}
}

func TestLogoutAndChangePassword(t *testing.T) {
	svc, store, jwtMgr, _ := setupAuthTest(t)
	ctx := context.Background()

	pair1, _, err := svc.Login(ctx, "0004", "Socio#2026!", "192.0.2.1")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	claims1, _ := jwtMgr.ParseAccess(pair1.AccessToken)

	if err := svc.Logout(ctx, claims1, pair1.RefreshToken, true); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	if !store.revokedJTIs[uuid.MustParse(claims1.JTI)] {
		t.Error("Logout debe revocar el jti actual")
	}
	if _, ok := store.revokedBefore[2]; !ok {
		t.Error("Logout con allSessions=true debe registrar corte global")
	}

	// Nuevo login y cambio de contraseña
	pair2, _, err := svc.Login(ctx, "0004", "Socio#2026!", "192.0.2.1")
	if err != nil {
		t.Fatalf("Login 2: %v", err)
	}
	claims2, _ := jwtMgr.ParseAccess(pair2.AccessToken)

	if _, err := svc.ChangePassword(ctx, claims2, "mala", "NuevaPass#99"); !errors.Is(err, domain.ErrWrongPassword) {
		t.Fatalf("esperado ErrWrongPassword, got %v", err)
	}
	pair3, err := svc.ChangePassword(ctx, claims2, "Socio#2026!", "NuevaPass#99")
	if err != nil {
		t.Fatalf("ChangePassword: %v", err)
	}
	if pair3.AccessToken == "" || pair3.RefreshToken == "" {
		t.Fatal("se esperaba par nuevo tras cambiar contraseña")
	}
	if _, _, err := svc.Login(ctx, "0004", "NuevaPass#99", "192.0.2.1"); err != nil {
		t.Fatalf("Login con nueva contraseña falló: %v", err)
	}
}
