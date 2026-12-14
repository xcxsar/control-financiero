package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"

	"control-financiero-backend/internal/core/domain"
	"control-financiero-backend/internal/core/ports"
)

const (
	maxPasswordAttemptsPerHour = 5
	maxCutWait                 = 2 * time.Second
)

// SetPasswordChange habilita ChangePassword con la transacción y el registro
// de intentos dados.
func (s *AuthService) SetPasswordChange(tx ports.PasswordChangeTx, attempts ports.PasswordAttemptStore) {
	s.passwordChange, s.passwordAttempts = tx, attempts
}

// ChangePassword cambia la contraseña del usuario autenticado, cierra todas
// sus sesiones previas en transacción y emite un nuevo par de tokens para este
// dispositivo.
func (s *AuthService) ChangePassword(ctx context.Context, claims *domain.AccessClaims, current, next string) (*domain.TokenPair, error) {
	if s.passwordChange == nil || s.passwordAttempts == nil {
		return nil, errors.New("auth: cambio de contraseña no configurado")
	}
	user, err := s.users.GetUserByID(ctx, claims.UserID)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !user.Activo) {
		return nil, domain.ErrInvalidCredentials
	}
	if err != nil {
		return nil, fmt.Errorf("auth: buscar usuario: %w", err)
	}

	if err := s.checkCurrentPassword(ctx, user, current); err != nil {
		return nil, err
	}
	if err := validatePassword(next); err != nil {
		return nil, err
	}
	if s.hasher.Compare(user.PasswordHash, []byte(next)) == nil {
		return nil, domain.NewValidationError("la contraseña nueva debe ser distinta de la actual")
	}
	hash, err := s.hasher.Hash([]byte(next))
	if err != nil {
		return nil, fmt.Errorf("auth: hashear contraseña: %w", err)
	}

	cut, err := s.passwordChange.ChangePassword(ctx, user.ID, hash)
	if err != nil {
		return nil, err
	}
	s.waitPastCut(cut)

	pair, err := s.issuePair(ctx, user, uuid.New())
	if err != nil {
		return nil, err
	}
	return &pair.TokenPair, nil
}

func (s *AuthService) checkCurrentPassword(ctx context.Context, user domain.User, current string) error {
	recent, err := s.passwordAttempts.CountRecentPasswordAttempts(ctx, user.ID)
	if err != nil {
		return fmt.Errorf("auth: contar intentos: %w", err)
	}
	if recent.Attempts >= maxPasswordAttemptsPerHour {
		retryAt := recent.Oldest.Add(time.Hour)
		return &domain.RateLimitError{
			Msg:     fmt.Sprintf("demasiados intentos con contraseña incorrecta; inténtalo de nuevo en %s", ceilMinutes(max(retryAt.Sub(s.now()), time.Minute))),
			RetryAt: retryAt,
		}
	}
	if err := s.hasher.Compare(user.PasswordHash, []byte(current)); err != nil {
		if err := s.passwordAttempts.InsertPasswordAttempt(ctx, user.ID); err != nil {
			return fmt.Errorf("auth: registrar intento: %w", err)
		}
		return domain.ErrWrongPassword
	}
	return nil
}

func (s *AuthService) waitPastCut(cut time.Time) {
	wait := cut.Truncate(time.Second).Add(time.Second).Sub(s.now())
	if wait <= 0 {
		return
	}
	if wait > maxCutWait {
		log.Printf("auth: el corte global está %s en el futuro; se espera %s", wait, maxCutWait)
		wait = maxCutWait
	}
	s.sleep(wait)
}
