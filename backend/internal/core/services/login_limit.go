package services

import (
	"context"
	"fmt"
	"log"
	"math"
	"net/netip"
	"time"

	"github.com/google/uuid"

	"control-financiero-backend/internal/core/domain"
	"control-financiero-backend/internal/core/ports"
)

const (
	loginAttemptWindow           = 15 * time.Minute
	maxLoginFailuresPerAccountIP = 5
	maxLoginFailuresPerAccount   = 50
	maxLoginFailuresPerIP        = 20
)

// SetLoginAttempts habilita el límite de intentos fallidos en Login.
func (s *AuthService) SetLoginAttempts(store ports.LoginAttemptStore) {
	s.loginAttempts = store
}

func (s *AuthService) reserveLoginAttempt(ctx context.Context, accountKey, ip string) (uuid.UUID, error) {
	id, err := s.loginAttempts.InsertLoginAttempt(ctx, accountKey, ip)
	if err != nil {
		return uuid.Nil, fmt.Errorf("auth: registrar intento de login: %w", err)
	}
	recent, err := s.loginAttempts.CountRecentLoginAttempts(ctx, accountKey, ip, id)
	if err != nil {
		s.dropLoginAttempt(ctx, id)
		return uuid.Nil, fmt.Errorf("auth: contar intentos de login: %w", err)
	}

	var retryAt time.Time
	for _, l := range []struct {
		attempts int32
		limit    int
		oldest   time.Time
	}{
		{recent.PairAttempts, maxLoginFailuresPerAccountIP, recent.PairOldest},
		{recent.AccountAttempts, maxLoginFailuresPerAccount, recent.AccountOldest},
		{recent.IPAttempts, maxLoginFailuresPerIP, recent.IPOldest},
	} {
		if int(l.attempts) >= l.limit {
			if at := l.oldest.Add(loginAttemptWindow); at.After(retryAt) {
				retryAt = at
			}
		}
	}
	if retryAt.IsZero() {
		return id, nil
	}
	s.dropLoginAttempt(ctx, id)
	return uuid.Nil, &domain.RateLimitError{
		Msg:     fmt.Sprintf("demasiados intentos; inténtalo de nuevo en %s", ceilMinutes(retryAt.Sub(s.now()))),
		RetryAt: retryAt,
	}
}

func (s *AuthService) clearLoginFailures(ctx context.Context, attempt uuid.UUID, accountKey string) {
	s.dropLoginAttempt(ctx, attempt)
	if err := s.loginAttempts.ClearLoginAttempts(context.WithoutCancel(ctx), accountKey); err != nil {
		log.Printf("auth: reiniciar intentos de login de %s: %v", accountKey, err)
	}
}

func (s *AuthService) dropLoginAttempt(ctx context.Context, id uuid.UUID) {
	if err := s.loginAttempts.DeleteLoginAttempt(context.WithoutCancel(ctx), id); err != nil {
		log.Printf("auth: retirar intento de login %s: %v", id, err)
	}
}

func loginIPKey(ip string) string {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return ip
	}
	addr = addr.Unmap().WithZone("")
	if addr.Is6() {
		if prefix, err := addr.Prefix(64); err == nil {
			return prefix.String()
		}
	}
	return addr.String()
}

func ceilMinutes(d time.Duration) string {
	n := max(int(math.Ceil(d.Minutes())), 1)
	if n == 1 {
		return "1 minuto"
	}
	return fmt.Sprintf("%d minutos", n)
}
