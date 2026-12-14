package httpapi

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"control-financiero-backend/internal/adapters/primary/http/dto"
	"control-financiero-backend/internal/adapters/primary/http/middleware"
	"control-financiero-backend/internal/core/domain"
	"control-financiero-backend/internal/core/ports"
	"control-financiero-backend/internal/core/services"
)

// FinanceHandler expone los endpoints operativos y de consulta financiera.
type FinanceHandler struct {
	finance *services.FinanceService
}

// NewFinanceHandler crea un FinanceHandler.
func NewFinanceHandler(finance *services.FinanceService) *FinanceHandler {
	return &FinanceHandler{finance: finance}
}

// Dashboard: GET /api/v1/admin/dashboard
func (h *FinanceHandler) Dashboard(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "no autorizado")
		return
	}
	res, err := h.finance.GetDashboard(r.Context(), claims)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// ListMembers: GET /api/v1/members
func (h *FinanceHandler) ListMembers(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "no autorizado")
		return
	}
	items, err := h.finance.ListMembers(r.Context(), claims)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

// CreateMember: POST /api/v1/members
func (h *FinanceHandler) CreateMember(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "no autorizado")
		return
	}
	var req dto.CreateMemberRequest
	if err := decodeBody(w, r, &req); err != nil {
		return
	}
	created, err := h.finance.CreateMember(r.Context(), claims, services.CreateMemberInput{
		NombreCompleto:   req.NombreCompleto,
		Correo:           req.Correo,
		NumeroSocio:      req.NumeroSocio,
		Password:         req.Password,
		CuotaMensualBase: req.CuotaMensualBase,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// UpdateMember: PATCH /api/v1/members/{id}
func (h *FinanceHandler) UpdateMember(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "no autorizado")
		return
	}
	memberID, err := parsePathID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "id de miembro inválido")
		return
	}
	var req dto.UpdateMemberRequest
	if err := decodeBody(w, r, &req); err != nil {
		return
	}
	updated, err := h.finance.UpdateMember(r.Context(), claims, memberID, req.CuotaMensualBase, req.Activo)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

// MemberStatement: GET /api/v1/members/{id}/statement
func (h *FinanceHandler) MemberStatement(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "no autorizado")
		return
	}
	memberID, err := parsePathID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "id de miembro inválido")
		return
	}
	st, err := h.finance.GetMemberStatement(r.Context(), claims, memberID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

// MyStatement: GET /api/v1/me/statement
func (h *FinanceHandler) MyStatement(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "no autorizado")
		return
	}
	st, err := h.finance.GetMyStatement(r.Context(), claims)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

// MyPayments: GET /api/v1/me/payments
func (h *FinanceHandler) MyPayments(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "no autorizado")
		return
	}
	items, err := h.finance.ListMyPayments(r.Context(), claims)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

// ListCharges: GET /api/v1/charges
func (h *FinanceHandler) ListCharges(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "no autorizado")
		return
	}
	items, err := h.finance.ListCharges(r.Context(), claims)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

// PreviewMonthlyCharges: GET /api/v1/charges/monthly/preview?period=YYYY-MM
func (h *FinanceHandler) PreviewMonthlyCharges(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "no autorizado")
		return
	}
	period := r.URL.Query().Get("period")
	prev, err := h.finance.PreviewMonthlyCharges(r.Context(), claims, period)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, prev)
}

// GenerateMonthlyCharges: POST /api/v1/charges/monthly
func (h *FinanceHandler) GenerateMonthlyCharges(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "no autorizado")
		return
	}
	var req dto.GenerateMonthlyRequest
	if err := decodeBody(w, r, &req); err != nil {
		return
	}
	created, err := h.finance.GenerateMonthlyCharges(r.Context(), claims, req.Period, req.FechaVencimiento)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// CreateExtraordinaryCharges: POST /api/v1/charges/extraordinary
func (h *FinanceHandler) CreateExtraordinaryCharges(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "no autorizado")
		return
	}
	var req dto.CreateExtraordinaryRequest
	if err := decodeBody(w, r, &req); err != nil {
		return
	}
	created, err := h.finance.CreateExtraordinaryCharges(r.Context(), claims, services.CreateExtraordinaryInput{
		Concepto:         req.Concepto,
		Categoria:        req.Categoria,
		MontoTotal:       req.MontoTotal,
		FechaEmision:     req.FechaEmision,
		FechaVencimiento: req.FechaVencimiento,
		TargetUserID:     req.TargetUserID,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// ListPayments: GET /api/v1/payments
func (h *FinanceHandler) ListPayments(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "no autorizado")
		return
	}
	items, err := h.finance.ListPayments(r.Context(), claims)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

// RegisterPayment: POST /api/v1/payments
func (h *FinanceHandler) RegisterPayment(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "no autorizado")
		return
	}
	var req dto.RegisterPaymentRequest
	if err := decodeBody(w, r, &req); err != nil {
		return
	}
	detalles := make([]ports.PaymentDetailInput, len(req.Detalles))
	for i, d := range req.Detalles {
		detalles[i] = ports.PaymentDetailInput{
			ChargeID:     d.ChargeID,
			MontoAbonado: d.MontoAbonado,
		}
	}
	created, err := h.finance.RegisterPayment(r.Context(), claims, services.RegisterPaymentInput{
		UserID:             req.UserID,
		MontoTotalRecibido: req.MontoTotalRecibido,
		MetodoPago:         req.MetodoPago,
		Referencia:         req.Referencia,
		Detalles:           detalles,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// ListExpenses: GET /api/v1/expenses
func (h *FinanceHandler) ListExpenses(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "no autorizado")
		return
	}
	res, err := h.finance.ListExpenses(r.Context(), claims)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// RegisterExpense: POST /api/v1/expenses
func (h *FinanceHandler) RegisterExpense(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "no autorizado")
		return
	}
	var req dto.RegisterExpenseRequest
	if err := decodeBody(w, r, &req); err != nil {
		return
	}
	created, err := h.finance.RegisterExpense(r.Context(), claims, services.RegisterExpenseInput{
		Concepto:       req.Concepto,
		Categoria:      req.Categoria,
		Monto:          req.Monto,
		FechaEgreso:    req.FechaEgreso,
		ComprobanteRef: req.ComprobanteRef,
		MetodoPago:     domain.PaymentMethod(req.MetodoPago),
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// CalculateCashCut: GET /api/v1/cash-cuts/calculate?fecha_inicio=YYYY-MM-DD&fecha_fin=YYYY-MM-DD
func (h *FinanceHandler) CalculateCashCut(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "no autorizado")
		return
	}
	start := r.URL.Query().Get("fecha_inicio")
	end := r.URL.Query().Get("fecha_fin")
	res, err := h.finance.CalculateCashCut(r.Context(), claims, start, end)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// SaveCashCut: POST /api/v1/cash-cuts
func (h *FinanceHandler) SaveCashCut(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "no autorizado")
		return
	}
	var req dto.SaveCashCutRequest
	if err := decodeBody(w, r, &req); err != nil {
		return
	}
	rec, err := h.finance.SaveCashCut(r.Context(), claims, req.FechaInicio, req.FechaFin, req.Observaciones)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, rec)
}

// ListCashCuts: GET /api/v1/cash-cuts
func (h *FinanceHandler) ListCashCuts(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "no autorizado")
		return
	}
	items, err := h.finance.ListCashCuts(r.Context(), claims)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func parsePathID(r *http.Request, name string) (int32, error) {
	raw := chi.URLParam(r, name)
	id64, err := strconv.ParseInt(raw, 10, 32)
	if err != nil || id64 <= 0 {
		return 0, domain.NewValidationError("identificador inválido")
	}
	return int32(id64), nil
}
