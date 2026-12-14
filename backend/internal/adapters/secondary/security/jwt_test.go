package security

import (
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"control-financiero-backend/internal/core/domain"
)

const testSecret = "0123456789abcdef0123456789abcdef"

func TestJWTGenerateAndParse(t *testing.T) {
	m := NewJWTManager(testSecret, 15*time.Minute)
	token, err := m.GenerateAccess(42, domain.RoleAdmin)
	if err != nil {
		t.Fatalf("GenerateAccess: %v", err)
	}

	claims, err := m.ParseAccess(token)
	if err != nil {
		t.Fatalf("ParseAccess: %v", err)
	}
	if claims.UserID != 42 {
		t.Errorf("UserID = %d, esperado 42", claims.UserID)
	}
	if claims.Role != domain.RoleAdmin {
		t.Errorf("Role = %q, esperado ADMIN", claims.Role)
	}
	if _, err := uuid.Parse(claims.JTI); err != nil {
		t.Errorf("JTI inválido %q: %v", claims.JTI, err)
	}
}

func TestJWTRejectsWrongSecret(t *testing.T) {
	m1 := NewJWTManager(testSecret, 15*time.Minute)
	m2 := NewJWTManager("fedcba9876543210fedcba9876543210", 15*time.Minute)

	token, err := m1.GenerateAccess(1, domain.RoleMember)
	if err != nil {
		t.Fatalf("GenerateAccess: %v", err)
	}
	if _, err := m2.ParseAccess(token); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("esperado ErrInvalidToken, got %v", err)
	}
}

func TestJWTExpiredRejectedByParseAndAllowedByRefreshParser(t *testing.T) {
	m := NewJWTManager(testSecret, -1*time.Minute)
	token, err := m.GenerateAccess(7, domain.RoleMember)
	if err != nil {
		t.Fatalf("GenerateAccess: %v", err)
	}

	if _, err := m.ParseAccess(token); !errors.Is(err, ErrExpiredToken) {
		t.Fatalf("esperado ErrExpiredToken, got %v", err)
	}

	claims, err := m.ParseAccessAllowExpired(token)
	if err != nil {
		t.Fatalf("ParseAccessAllowExpired: %v", err)
	}
	if claims.UserID != 7 || claims.Role != domain.RoleMember {
		t.Errorf("claims inesperados: %+v", claims)
	}
}

func TestJWTRejectsInvalidRoleAndAlgNone(t *testing.T) {
	m := NewJWTManager(testSecret, 15*time.Minute)

	// Token con rol desconocido
	badRole := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims{
		Role: domain.Role("SUPERADMIN"),
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    defaultIssuer,
			Subject:   "1",
			ID:        uuid.NewString(),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
		},
	})
	signedBadRole, err := badRole.SignedString([]byte(testSecret))
	if err != nil {
		t.Fatalf("SignedString: %v", err)
	}
	if _, err := m.ParseAccess(signedBadRole); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("esperado ErrInvalidToken por rol inválido, got %v", err)
	}

	// Token con alg=none
	noneTok := jwt.NewWithClaims(jwt.SigningMethodNone, accessClaims{
		Role: domain.RoleAdmin,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    defaultIssuer,
			Subject:   "1",
			ID:        uuid.NewString(),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
		},
	})
	signedNone, err := noneTok.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("SignedString none: %v", err)
	}
	if _, err := m.ParseAccess(signedNone); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("esperado ErrInvalidToken por alg=none, got %v", err)
	}
}
