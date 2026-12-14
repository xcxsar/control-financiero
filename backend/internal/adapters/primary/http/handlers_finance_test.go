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

	"github.com/shopspring/decimal"
	"golang.org/x/crypto/bcrypt"

	chimw "control-financiero-backend/internal/adapters/primary/http/middleware"
	"control-financiero-backend/internal/adapters/secondary/security"
	"control-financiero-backend/internal/core/domain"
	"control-financiero-backend/internal/core/ports"
	"control-financiero-backend/internal/core/services"
)

type stubFinanceStore struct {
	members  map[int32]domain.MemberSummary
	charges  map[int32]domain.Charge
	payments []domain.Payment
	expenses []domain.Expense
	nextID   int32
}

func newStubFinanceStore() *stubFinanceStore {
	return &stubFinanceStore{
		members: map[int32]domain.MemberSummary{
			2: {
				ID:               2,
				NumeroSocio:      "0001",
				NombreCompleto:   "Paola García Félix",
				Correo:           "paola@controlfinanciero.local",
				CuotaMensualBase: decimal.RequireFromString("650.00"),
				Activo:           true,
			},
		},
		charges: map[int32]domain.Charge{
			1: {
				ID:             1,
				Folio:          "C-00001",
				UserID:         2,
				MemberNumber:   "0001",
				MemberName:     "Paola García Félix",
				TipoCargo:      domain.ChargeTypeMonthly,
				Concepto:       "Cuota ordinaria dic 2026",
				Categoria:      "Cuota mensual",
				MontoTotal:     decimal.RequireFromString("650.00"),
				MontoPagado:    decimal.Zero,
				SaldoPendiente: decimal.RequireFromString("650.00"),
				Estatus:        domain.ChargeStatusPending,
				FechaEmision:   "2026-12-01",
			},
		},
		nextID: 10,
	}
}

func (s *stubFinanceStore) ListMembers(_ context.Context) ([]domain.MemberSummary, error) {
	out := make([]domain.MemberSummary, 0, len(s.members))
	for _, m := range s.members {
		out = append(out, m)
	}
	return out, nil
}
func (s *stubFinanceStore) GetMemberSummary(_ context.Context, userID int32) (domain.MemberSummary, error) {
	m, ok := s.members[userID]
	if !ok {
		return domain.MemberSummary{}, sql.ErrNoRows
	}
	return m, nil
}
func (s *stubFinanceStore) CreateMember(_ context.Context, arg ports.CreateMemberParams) (domain.MemberSummary, error) {
	s.nextID++
	m := domain.MemberSummary{ID: s.nextID, NumeroSocio: "0002", NombreCompleto: arg.NombreCompleto, Correo: arg.Correo, CuotaMensualBase: arg.CuotaMensualBase, Activo: true}
	s.members[m.ID] = m
	return m, nil
}
func (s *stubFinanceStore) UpdateMember(_ context.Context, arg ports.UpdateMemberParams) (domain.MemberSummary, error) {
	m := s.members[arg.UserID]
	m.CuotaMensualBase = arg.CuotaMensualBase
	m.Activo = arg.Activo
	s.members[arg.UserID] = m
	return m, nil
}
func (s *stubFinanceStore) ListCharges(_ context.Context, userID *int32) ([]domain.Charge, error) {
	var out []domain.Charge
	for _, c := range s.charges {
		if userID == nil || c.UserID == *userID {
			out = append(out, c)
		}
	}
	return out, nil
}
func (s *stubFinanceStore) PreviewMonthlyCharges(_ context.Context, _, _ int16) (domain.MonthlyPreview, error) {
	return domain.MonthlyPreview{Period: "2026-12", TargetsCount: 1, TotalAmount: decimal.RequireFromString("650.00")}, nil
}
func (s *stubFinanceStore) GenerateMonthlyCharges(_ context.Context, _ ports.CreateMonthlyChargesParams) ([]domain.Charge, error) {
	return []domain.Charge{s.charges[1]}, nil
}
func (s *stubFinanceStore) CreateExtraordinaryCharges(_ context.Context, _ ports.CreateExtraordinaryChargeParams) ([]domain.Charge, error) {
	return nil, nil
}
func (s *stubFinanceStore) ListPayments(_ context.Context, userID *int32) ([]domain.Payment, error) {
	var out []domain.Payment
	for _, p := range s.payments {
		if userID == nil || p.UserID == *userID {
			out = append(out, p)
		}
	}
	return out, nil
}
func (s *stubFinanceStore) RegisterPaymentTx(_ context.Context, arg ports.RegisterPaymentParams) (domain.Payment, error) {
	s.nextID++
	p := domain.Payment{
		ID:                 s.nextID,
		Recibo:             domain.FormatReceiptNumber(s.nextID),
		UserID:             arg.UserID,
		RegisteredByID:     arg.RegisteredByID,
		FechaPago:          time.Now(),
		MontoTotalRecibido: arg.MontoTotalRecibido,
		MetodoPago:         arg.MetodoPago,
		Referencia:         arg.Referencia,
	}
	s.payments = append(s.payments, p)
	return p, nil
}
func (s *stubFinanceStore) ListExpenses(_ context.Context) ([]domain.Expense, error) {
	return s.expenses, nil
}
func (s *stubFinanceStore) RegisterExpenseTx(_ context.Context, arg ports.RegisterExpenseParams) (domain.Expense, error) {
	bal, _ := s.GetGlobalBalance(context.Background())
	if arg.Monto.GreaterThan(bal.SaldoAcumuladoGlobal) {
		return domain.Expense{}, domain.ErrInsufficientFunds
	}
	s.nextID++
	e := domain.Expense{ID: s.nextID, Concepto: arg.Concepto, Categoria: arg.Categoria, Monto: arg.Monto, FechaEgreso: arg.FechaEgreso, ComprobanteRef: arg.ComprobanteRef, MetodoPago: arg.MetodoPago}
	s.expenses = append(s.expenses, e)
	return e, nil
}
func (s *stubFinanceStore) GetGlobalBalance(_ context.Context) (domain.GlobalBalance, error) {
	in, out := decimal.Zero, decimal.Zero
	for _, p := range s.payments {
		in = in.Add(p.MontoTotalRecibido)
	}
	for _, e := range s.expenses {
		out = out.Add(e.Monto)
	}
	return domain.GlobalBalance{TotalIngresos: in, TotalEgresos: out, SaldoAcumuladoGlobal: in.Sub(out)}, nil
}
func (s *stubFinanceStore) GetMonthlyFlow(_ context.Context, _ []string) ([]domain.MonthlyFlowPoint, error) {
	return nil, nil
}
func (s *stubFinanceStore) GetMonthChargeStats(_ context.Context, _, _ int16) (domain.MonthChargeStats, error) {
	return domain.MonthChargeStats{}, nil
}
func (s *stubFinanceStore) ListRecentMovements(_ context.Context, _ int) ([]domain.RecentMovement, error) {
	return nil, nil
}
func (s *stubFinanceStore) CalculateCashCut(_ context.Context, startDate, endDate time.Time) (domain.CashCutCalculation, error) {
	return domain.CashCutCalculation{
		FechaInicio: startDate.Format("2006-01-02"),
		FechaFin:    endDate.Format("2006-01-02"),
		SaldoFinal:  decimal.Zero,
	}, nil
}
func (s *stubFinanceStore) SaveCashCutTx(_ context.Context, arg ports.SaveCashCutParams) (domain.CashCutRecord, error) {
	return domain.CashCutRecord{ID: 1, RegisteredByID: arg.RegisteredByID, FechaInicio: arg.FechaInicio, FechaFin: arg.FechaFin}, nil
}
func (s *stubFinanceStore) ListCashCuts(_ context.Context) ([]domain.CashCutRecord, error) {
	return nil, nil
}

func TestFinanceHTTPRoutesRoleAndACID(t *testing.T) {
	authRepo := newMemRepo()
	hash, _ := bcrypt.GenerateFromPassword([]byte("Socio#2026!"), bcrypt.MinCost)
	socio := "0001"
	authRepo.users[2] = domain.User{
		ID:             2,
		NumeroSocio:    &socio,
		NombreCompleto: "Paola García Félix",
		Correo:         "paola@controlfinanciero.local",
		PasswordHash:   string(hash),
		Rol:            domain.RoleMember,
		Activo:         true,
	}

	jwtMgr := security.NewJWTManager("0123456789abcdef0123456789abcdef", 15*time.Minute)
	authSvc := services.NewAuthService(authRepo, authRepo, authRepo, fastHasher{}, jwtMgr, 7*24*time.Hour)
	finStore := newStubFinanceStore()
	finSvc := services.NewFinanceService(finStore, fastHasher{})

	router := NewRouter(RouterOptions{
		Auth:           NewAuthHandler(authSvc, jwtMgr),
		Finance:        NewFinanceHandler(finSvc),
		JWT:            jwtMgr,
		Revocation:     chimw.NewRevocationChecker(authRepo),
		AllowedOrigins: []string{"http://localhost:5173"},
	})

	adminTok, _ := jwtMgr.GenerateAccess(1, domain.RoleAdmin)
	memberTok, _ := jwtMgr.GenerateAccess(2, domain.RoleMember)

	// 1. MIEMBRO bloqueado (403) en endpoints ADMIN
	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/v1/admin/dashboard"},
		{http.MethodGet, "/api/v1/members"},
		{http.MethodGet, "/api/v1/members/2/statement"},
		{http.MethodGet, "/api/v1/charges"},
		{http.MethodGet, "/api/v1/payments"},
		{http.MethodGet, "/api/v1/expenses"},
		{http.MethodGet, "/api/v1/cash-cuts/calculate?fecha_inicio=2026-12-01&fecha_fin=2026-12-13"},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Header.Set("Authorization", "Bearer "+memberTok)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Errorf("%s %s como MIEMBRO: status = %d, esperado 403", tc.method, tc.path, rec.Code)
		}
	}

	// 2. MIEMBRO sí accede a /api/v1/me/statement (200)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me/statement", nil)
	req.Header.Set("Authorization", "Bearer "+memberTok)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("/me/statement: status = %d, body = %s", rec.Code, rec.Body.String())
	}

	// 3. ADMIN bloqueado (403) en /api/v1/me/statement
	req = httptest.NewRequest(http.MethodGet, "/api/v1/me/statement", nil)
	req.Header.Set("Authorization", "Bearer "+adminTok)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("/me/statement como ADMIN: status = %d, esperado 403", rec.Code)
	}

	// 4. ADMIN registra abono (201)
	payBody, _ := json.Marshal(map[string]any{
		"id_usuario":           2,
		"monto_total_recibido": "650.00",
		"metodo_pago":          "TRANSFERENCIA",
		"referencia":           "SPEI 12345",
		"detalles":             []map[string]any{{"id_cargo": 1, "monto_abonado": "650.00"}},
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/payments", bytes.NewReader(payBody))
	req.Header.Set("Authorization", "Bearer "+adminTok)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /payments: status = %d, body = %s", rec.Code, rec.Body.String())
	}

	// 5. ADMIN intenta egreso por encima del saldo (700 > 650) -> 422
	expBody, _ := json.Marshal(map[string]any{
		"concepto":        "Mantenimiento",
		"categoria":       "Mantenimiento",
		"monto":           "700.00",
		"fecha_egreso":    time.Now().Format("2006-01-02"),
		"comprobante_ref": "FAC-01",
		"metodo_pago":     "EFECTIVO",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/expenses", bytes.NewReader(expBody))
	req.Header.Set("Authorization", "Bearer "+adminTok)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("POST /expenses sin fondos: status = %d, esperado 422, body = %s", rec.Code, rec.Body.String())
	}
}
