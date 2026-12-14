// Package services implementa los casos de uso del núcleo de negocio.
package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"control-financiero-backend/internal/core/domain"
	"control-financiero-backend/internal/core/ports"
)

const (
	minPasswordChars = 8
	maxPasswordBytes = 72 // bcrypt ignora lo que excede 72 bytes
)

// dummyHash es un hash bcrypt (coste 12) válido usado cuando el usuario no
// existe, para igualar el tiempo de respuesta en Login y no filtrar cuentas.
const dummyHash = "$2a$12$DwPSk67AN5gwogfqGQ7LPOtig2kS80tsp4.w5eP6ERF30881lLJ.G"

// AuthService implementa login, rotación de refresh tokens, logout, perfil
// autenticado y cambio de contraseña.
type AuthService struct {
	users      ports.UserStore
	tokens     ports.TokenStore
	revocation ports.RevocationStore
	hasher     ports.PasswordHasher
	jwt        ports.TokenManager
	refreshTTL time.Duration

	passwordChange   ports.PasswordChangeTx
	passwordAttempts ports.PasswordAttemptStore
	loginAttempts    ports.LoginAttemptStore

	now   func() time.Time
	sleep func(time.Duration)
}

// NewAuthService crea el servicio de autenticación.
func NewAuthService(
	users ports.UserStore,
	tokens ports.TokenStore,
	revocation ports.RevocationStore,
	hasher ports.PasswordHasher,
	jwt ports.TokenManager,
	refreshTTL time.Duration,
) *AuthService {
	return &AuthService{
		users:      users,
		tokens:     tokens,
		revocation: revocation,
		hasher:     hasher,
		jwt:        jwt,
		refreshTTL: refreshTTL,
		now:        time.Now,
		sleep:      time.Sleep,
	}
}

// Login valida credenciales (identifier puede ser correo o numero_socio) y
// emite el par inicial de access + refresh token.
func (s *AuthService) Login(ctx context.Context, identifier, password, ip string) (*domain.TokenPair, *domain.UserProfile, error) {
	trimmed := strings.TrimSpace(identifier)
	if trimmed == "" || password == "" {
		return nil, nil, domain.NewValidationError("identifier y password son requeridos")
	}

	var (
		user domain.User
		err  error
	)
	if strings.Contains(trimmed, "@") {
		user, err = s.users.GetUserByEmail(ctx, strings.ToLower(trimmed))
	} else {
		user, err = s.users.GetUserByMemberNumber(ctx, trimmed)
	}
	exists := err == nil
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, nil, fmt.Errorf("auth: buscar usuario: %w", err)
	}

	accountKey := domain.LoginIdentifierKey(strings.ToLower(trimmed))
	if exists {
		accountKey = domain.LoginAccountKey(user.ID)
	}

	var attempt uuid.UUID
	if s.loginAttempts != nil {
		if attempt, err = s.reserveLoginAttempt(ctx, accountKey, loginIPKey(ip)); err != nil {
			return nil, nil, err
		}
	}

	if !exists {
		_ = s.hasher.Compare(dummyHash, []byte(password))
		return nil, nil, domain.ErrInvalidCredentials
	}
	if err := s.hasher.Compare(user.PasswordHash, []byte(password)); err != nil {
		return nil, nil, domain.ErrInvalidCredentials
	}
	if s.loginAttempts != nil {
		s.clearLoginFailures(ctx, attempt, accountKey)
	}

	if !user.Activo {
		return nil, nil, domain.ErrAccountDisabled
	}

	pair, err := s.issuePair(ctx, user, uuid.New())
	if err != nil {
		return nil, nil, err
	}
	profile := domain.ProfileFromUser(user)
	return &pair.TokenPair, &profile, nil
}

// Refresh rota un refresh token vigente a cambio del access token previo
// (verificado en firma, tolerando expiración). Si se reutiliza un refresh
// token ya revocado, revoca toda la familia y devuelve ErrRefreshReuse.
func (s *AuthService) Refresh(ctx context.Context, refreshToken string, claims *domain.AccessClaims) (*domain.TokenPair, error) {
	if claims == nil || strings.TrimSpace(refreshToken) == "" {
		return nil, domain.ErrInvalidRefresh
	}
	tokenHash := hashToken(refreshToken)
	stored, err := s.tokens.GetRefreshTokenByHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrInvalidRefresh
		}
		return nil, fmt.Errorf("auth: consultar refresh token: %w", err)
	}
	if claims.UserID != stored.UserID {
		return nil, domain.ErrInvalidRefresh
	}
	if stored.Revoked {
		if err := s.tokens.RevokeRefreshTokenFamily(ctx, stored.FamilyID); err != nil {
			return nil, fmt.Errorf("auth: revocar familia: %w", err)
		}
		return nil, domain.ErrRefreshReuse
	}
	if !stored.ExpiresAt.After(s.now()) {
		return nil, domain.ErrInvalidRefresh
	}

	rows, err := s.tokens.RevokeRefreshToken(ctx, tokenHash)
	if err != nil {
		return nil, fmt.Errorf("auth: revocar refresh: %w", err)
	}
	if rows == 0 {
		if err := s.tokens.RevokeRefreshTokenFamily(ctx, stored.FamilyID); err != nil {
			return nil, fmt.Errorf("auth: revocar familia: %w", err)
		}
		return nil, domain.ErrRefreshReuse
	}

	// Revocar el access token previo si aún no ha expirado.
	if claims.ExpiresAt.After(s.now()) {
		if err := s.revokeCurrentAccess(ctx, claims); err != nil {
			return nil, err
		}
	}

	user, err := s.users.GetUserByID(ctx, stored.UserID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrInvalidRefresh
	}
	if err != nil {
		return nil, fmt.Errorf("auth: leer usuario de refresh token: %w", err)
	}
	if !user.Activo {
		_ = s.tokens.RevokeRefreshTokenFamily(ctx, stored.FamilyID)
		return nil, domain.ErrAccountDisabled
	}

	pair, err := s.issuePair(ctx, user, stored.FamilyID)
	if err != nil {
		return nil, err
	}
	if err := s.tokens.SetRefreshTokenReplacedBy(ctx, stored.ID, pair.refreshID); err != nil {
		return nil, fmt.Errorf("auth: enlazar replaced_by: %w", err)
	}
	return &pair.TokenPair, nil
}

// Logout revoca el refresh token actual, añade el jti del access token a la
// denylist y, si allSessions es true, aplica un corte global al usuario.
func (s *AuthService) Logout(ctx context.Context, claims *domain.AccessClaims, refreshToken string, allSessions bool) error {
	if claims == nil {
		return domain.ErrInvalidCredentials
	}
	if _, err := s.tokens.RevokeRefreshToken(ctx, hashToken(refreshToken)); err != nil {
		return fmt.Errorf("auth: revocar refresh en logout: %w", err)
	}
	if err := s.revokeCurrentAccess(ctx, claims); err != nil {
		return err
	}
	if allSessions {
		if err := s.revocation.RevokeAllUserAccessTokens(ctx, claims.UserID); err != nil {
			return fmt.Errorf("auth: corte global de access tokens: %w", err)
		}
		if err := s.tokens.RevokeAllRefreshTokensByUser(ctx, claims.UserID); err != nil {
			return fmt.Errorf("auth: revocar todos los refresh tokens: %w", err)
		}
	}
	return nil
}

// Me devuelve el perfil actual del usuario autenticado.
func (s *AuthService) Me(ctx context.Context, claims *domain.AccessClaims) (*domain.UserProfile, error) {
	if claims == nil {
		return nil, domain.ErrInvalidCredentials
	}
	user, err := s.users.GetUserByID(ctx, claims.UserID)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !user.Activo) {
		return nil, domain.ErrInvalidCredentials
	}
	if err != nil {
		return nil, fmt.Errorf("auth: consultar perfil: %w", err)
	}
	profile := domain.ProfileFromUser(user)
	return &profile, nil
}

type issuedPair struct {
	domain.TokenPair
	refreshID uuid.UUID
}

func (s *AuthService) issuePair(ctx context.Context, user domain.User, familyID uuid.UUID) (*issuedPair, error) {
	access, err := s.jwt.GenerateAccess(user.ID, user.Rol)
	if err != nil {
		return nil, fmt.Errorf("auth: generar access token: %w", err)
	}
	rawRefresh, err := newRefreshToken()
	if err != nil {
		return nil, err
	}
	stored, err := s.tokens.InsertRefreshToken(ctx, user.ID, hashToken(rawRefresh), familyID, s.now().Add(s.refreshTTL))
	if err != nil {
		return nil, fmt.Errorf("auth: guardar refresh token: %w", err)
	}
	return &issuedPair{
		TokenPair: domain.TokenPair{
			AccessToken:  access,
			RefreshToken: rawRefresh,
			ExpiresInSec: int64(s.jwt.TTL().Seconds()),
		},
		refreshID: stored.ID,
	}, nil
}

func (s *AuthService) revokeCurrentAccess(ctx context.Context, claims *domain.AccessClaims) error {
	jti, err := uuid.Parse(claims.JTI)
	if err != nil {
		return fmt.Errorf("auth: jti inválido en claims: %w", err)
	}
	if err := s.revocation.RevokeAccessToken(ctx, jti, claims.UserID, claims.ExpiresAt); err != nil {
		return fmt.Errorf("auth: revocar access token: %w", err)
	}
	return nil
}

func validatePassword(pw string) error {
	if utf8.RuneCountInString(pw) < minPasswordChars {
		return domain.NewValidationError(fmt.Sprintf("la contraseña debe tener al menos %d caracteres", minPasswordChars))
	}
	if len(pw) > maxPasswordBytes {
		return domain.NewValidationError(fmt.Sprintf("la contraseña no puede superar %d bytes", maxPasswordBytes))
	}
	var hasLetter, hasDigit, hasSpecial bool
	for _, r := range pw {
		switch {
		case unicode.IsLetter(r):
			hasLetter = true
		case unicode.IsDigit(r):
			hasDigit = true
		case unicode.IsPunct(r) || unicode.IsSymbol(r):
			hasSpecial = true
		}
	}
	if !hasLetter || !hasDigit || !hasSpecial {
		return domain.NewValidationError("la contraseña debe incluir letras, números y caracteres especiales")
	}
	return nil
}

func newRefreshToken() (string, error) {
	buf := make([]byte, 64)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("auth: generar refresh token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
