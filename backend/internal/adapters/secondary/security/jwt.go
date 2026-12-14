package security

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"control-financiero-backend/internal/core/domain"
)

const defaultIssuer = "control-financiero-backend"

type accessClaims struct {
	Role domain.Role `json:"rol"`
	jwt.RegisteredClaims
}

// Errores del manager JWT. El middleware los traduce a 401.
var (
	ErrInvalidToken = errors.New("security: token inválido")
	ErrExpiredToken = errors.New("security: token expirado")
)

// JWTManager emite y valida Access Tokens firmados con HMAC-SHA256 (HS256).
type JWTManager struct {
	secret []byte
	issuer string
	ttl    time.Duration
}

// NewJWTManager crea un manager JWT. secret debe tener al menos 32 bytes.
func NewJWTManager(secret string, ttl time.Duration) *JWTManager {
	return &JWTManager{
		secret: []byte(secret),
		issuer: defaultIssuer,
		ttl:    ttl,
	}
}

// GenerateAccess firma un Access Token con jti único para revocación.
func (m *JWTManager) GenerateAccess(userID int32, role domain.Role) (string, error) {
	now := time.Now()
	claims := accessClaims{
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			Subject:   strconv.FormatInt(int64(userID), 10),
			ID:        uuid.NewString(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.ttl)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("security: firmar access token: %w", err)
	}
	return signed, nil
}

// ParseAccess valida firma, método, emisor y vigencia del Access Token.
func (m *JWTManager) ParseAccess(tokenStr string) (*domain.AccessClaims, error) {
	var claims accessClaims
	_, err := jwt.ParseWithClaims(tokenStr, &claims, func(t *jwt.Token) (interface{}, error) {
		return m.secret, nil
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(m.issuer),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	return toDomainClaims(&claims)
}

// ParseAccessAllowExpired valida firma, método y emisor igual que ParseAccess,
// pero tolera un exp vencido para usarlo en POST /api/v1/auth/refresh.
func (m *JWTManager) ParseAccessAllowExpired(tokenStr string) (*domain.AccessClaims, error) {
	var claims accessClaims
	_, err := jwt.ParseWithClaims(tokenStr, &claims, func(t *jwt.Token) (interface{}, error) {
		return m.secret, nil
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithoutClaimsValidation(),
	)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	if claims.Issuer != m.issuer {
		return nil, fmt.Errorf("%w: emisor inválido", ErrInvalidToken)
	}
	if claims.ExpiresAt == nil {
		return nil, fmt.Errorf("%w: falta exp", ErrInvalidToken)
	}
	return toDomainClaims(&claims)
}

func toDomainClaims(claims *accessClaims) (*domain.AccessClaims, error) {
	id64, err := strconv.ParseInt(claims.Subject, 10, 32)
	if err != nil || id64 <= 0 {
		return nil, fmt.Errorf("%w: sub inválido", ErrInvalidToken)
	}
	if !claims.Role.Valid() {
		return nil, fmt.Errorf("%w: rol inválido", ErrInvalidToken)
	}
	if claims.ID == "" || claims.IssuedAt == nil {
		return nil, fmt.Errorf("%w: faltan jti o iat", ErrInvalidToken)
	}
	if _, err := uuid.Parse(claims.ID); err != nil {
		return nil, fmt.Errorf("%w: jti inválido", ErrInvalidToken)
	}
	return &domain.AccessClaims{
		UserID:    int32(id64),
		Role:      claims.Role,
		JTI:       claims.ID,
		IssuedAt:  claims.IssuedAt.Time,
		ExpiresAt: claims.ExpiresAt.Time,
	}, nil
}

// TTL devuelve la vigencia configurada de los Access Tokens.
func (m *JWTManager) TTL() time.Duration { return m.ttl }
