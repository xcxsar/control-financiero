// Package httpapi define los adaptadores HTTP de entrada sobre Chi v5.
package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"math"
	"net"
	"net/http"
	"strconv"
	"time"

	"control-financiero-backend/internal/adapters/primary/http/dto"
	"control-financiero-backend/internal/adapters/primary/http/middleware"
	"control-financiero-backend/internal/core/domain"
	"control-financiero-backend/internal/core/services"
)

const msgPasswordChanged = "Contraseña actualizada. Se cerraron tus sesiones anteriores."

// ExpiredAccessParser valida Access Tokens tolerando expiración (para /auth/refresh).
type ExpiredAccessParser interface {
	ParseAccessAllowExpired(token string) (*domain.AccessClaims, error)
}

type expiredAccessValidator struct{ p ExpiredAccessParser }

func (v expiredAccessValidator) ParseAccess(token string) (*domain.AccessClaims, error) {
	return v.p.ParseAccessAllowExpired(token)
}

// AuthHandler expone los endpoints de autenticación JWT.
type AuthHandler struct {
	auth           *services.AuthService
	previousAccess middleware.JWTValidator
}

// NewAuthHandler construye AuthHandler.
func NewAuthHandler(auth *services.AuthService, jwt ExpiredAccessParser) *AuthHandler {
	return &AuthHandler{
		auth:           auth,
		previousAccess: expiredAccessValidator{jwt},
	}
}

// Login maneja POST /api/v1/auth/login.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if err := decodeBody(w, r, &req); err != nil {
		return
	}
	if req.Identifier == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "identifier y password son requeridos")
		return
	}

	pair, profile, err := h.auth.Login(r.Context(), req.Identifier, req.Password, requestIP(r))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.AuthResponse{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		ExpiresIn:    pair.ExpiresInSec,
		User:         profile,
	})
}

// Refresh maneja POST /api/v1/auth/refresh.
// Exige el access token previo (aunque esté expirado) en Authorization: Bearer.
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	claims, err := middleware.ClaimsFromRequest(r, h.previousAccess)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "no autorizado")
		return
	}
	var req dto.RefreshRequest
	if err := decodeBody(w, r, &req); err != nil {
		return
	}
	if req.RefreshToken == "" {
		writeError(w, http.StatusBadRequest, "refresh_token es requerido")
		return
	}

	pair, err := h.auth.Refresh(r.Context(), req.RefreshToken, claims)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, pair)
}

// Logout maneja POST /api/v1/auth/logout.
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "no autorizado")
		return
	}
	var req dto.LogoutRequest
	if err := decodeBody(w, r, &req); err != nil {
		return
	}
	if req.RefreshToken == "" {
		writeError(w, http.StatusBadRequest, "refresh_token es requerido")
		return
	}
	if err := h.auth.Logout(r.Context(), claims, req.RefreshToken, req.AllSessions); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.MessageResponse{Message: "sesión cerrada"})
}

// ChangePassword maneja POST /api/v1/auth/password/change.
func (h *AuthHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "no autorizado")
		return
	}
	var req dto.ChangePasswordRequest
	if err := decodeBody(w, r, &req); err != nil {
		return
	}
	if req.CurrentPassword == "" || req.NewPassword == "" {
		writeError(w, http.StatusBadRequest, "current_password y new_password son requeridos")
		return
	}

	pair, err := h.auth.ChangePassword(r.Context(), claims, req.CurrentPassword, req.NewPassword)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.PasswordChangedResponse{
		Message:   msgPasswordChanged,
		TokenPair: *pair,
	})
}

// Me maneja GET /api/v1/auth/me.
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "no autorizado")
		return
	}
	profile, err := h.auth.Me(r.Context(), claims)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, profile)
}

func requestIP(r *http.Request) string {
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}

func writeServiceError(w http.ResponseWriter, err error) {
	var (
		valErr  *domain.ValidationError
		rateErr *domain.RateLimitError
	)
	switch {
	case errors.As(err, &valErr):
		writeError(w, http.StatusBadRequest, valErr.Msg)
	case errors.As(err, &rateErr):
		secs := max(int(math.Ceil(time.Until(rateErr.RetryAt).Seconds())), 1)
		w.Header().Set("Retry-After", strconv.Itoa(secs))
		writeError(w, http.StatusTooManyRequests, rateErr.Msg)
	case errors.Is(err, domain.ErrInvalidCredentials):
		writeError(w, http.StatusUnauthorized, "credenciales inválidas")
	case errors.Is(err, domain.ErrAccountDisabled):
		writeError(w, http.StatusForbidden, "tu cuenta está desactivada; contacta al administrador")
	case errors.Is(err, domain.ErrWrongPassword):
		writeError(w, http.StatusUnauthorized, "la contraseña actual es incorrecta")
	case errors.Is(err, domain.ErrRefreshReuse):
		writeError(w, http.StatusUnauthorized, "refresh token reutilizado; sesión revocada")
	case errors.Is(err, domain.ErrInvalidRefresh):
		writeError(w, http.StatusUnauthorized, "refresh token inválido")
	case errors.Is(err, domain.ErrForbidden):
		writeError(w, http.StatusForbidden, "no tienes permisos para acceder a este recurso")
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, "no encontrado")
	case errors.Is(err, domain.ErrDuplicateMember):
		writeError(w, http.StatusConflict, "ya existe un miembro con ese correo o número de socio")
	case errors.Is(err, domain.ErrInsufficientFunds):
		writeError(w, http.StatusUnprocessableEntity, "fondos insuficientes en el saldo acumulado global")
	case errors.Is(err, domain.ErrExceedsBalance):
		writeError(w, http.StatusUnprocessableEntity, "el monto abonado excede el saldo pendiente del cargo")
	case errors.Is(err, domain.ErrChargeNotPayable):
		writeError(w, http.StatusUnprocessableEntity, "el cargo no pertenece al miembro o ya está liquidado")
	case errors.Is(err, domain.ErrInvalidPaymentDetails):
		writeError(w, http.StatusBadRequest, "la suma de detalles no coincide con el monto total recibido")
	default:
		log.Printf("error interno: %v", err)
		writeError(w, http.StatusInternalServerError, "error interno")
	}
}

func decodeBody(w http.ResponseWriter, r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "solicitud inválida")
		return err
	}
	return nil
}

func writeJSON(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, dto.ErrorResponse{Error: msg})
}
