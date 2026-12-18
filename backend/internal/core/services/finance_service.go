package services

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"control-financiero-backend/internal/core/domain"
	"control-financiero-backend/internal/core/ports"
)

var monthNamesES = [...]string{
	"ene", "feb", "mar", "abr", "may", "jun",
	"jul", "ago", "sep", "oct", "nov", "dic",
}

// FinanceService implementa las reglas de negocio, aislamiento por rol/propiedad
// y validaciones financieras del sistema.
type FinanceService struct {
	store  ports.FinanceStore
	hasher ports.PasswordHasher
	now    func() time.Time
}

// NewFinanceService crea una instancia de FinanceService.
func NewFinanceService(store ports.FinanceStore, hasher ports.PasswordHasher) *FinanceService {
	return &FinanceService{
		store:  store,
		hasher: hasher,
		now:    time.Now,
	}
}

func requireAdmin(claims *domain.AccessClaims) error {
	if claims == nil {
		return domain.ErrInvalidCredentials
	}
	if claims.Role != domain.RoleAdmin {
		return domain.ErrForbidden
	}
	return nil
}

// --- Miembros ---

type CreateMemberInput struct {
	NombreCompleto   string
	Correo           string
	NumeroSocio      string
	Password         string
	CuotaMensualBase decimal.Decimal
}

func (s *FinanceService) ListMembers(ctx context.Context, claims *domain.AccessClaims) ([]domain.MemberSummary, error) {
	if err := requireAdmin(claims); err != nil {
		return nil, err
	}
	return s.store.ListMembers(ctx)
}

func (s *FinanceService) CreateMember(ctx context.Context, claims *domain.AccessClaims, in CreateMemberInput) (domain.MemberSummary, error) {
	if err := requireAdmin(claims); err != nil {
		return domain.MemberSummary{}, err
	}
	name := strings.TrimSpace(in.NombreCompleto)
	email := strings.ToLower(strings.TrimSpace(in.Correo))
	socio := strings.TrimSpace(in.NumeroSocio)

	if len([]rune(name)) < 3 {
		return domain.MemberSummary{}, domain.NewValidationError("el nombre completo debe tener al menos 3 caracteres")
	}
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email || !strings.Contains(email, ".") {
		return domain.MemberSummary{}, domain.NewValidationError("el correo electrónico no es válido")
	}
	if !in.CuotaMensualBase.IsPositive() {
		return domain.MemberSummary{}, domain.NewValidationError("la cuota mensual debe ser mayor a cero")
	}
	if in.CuotaMensualBase.Exponent() < -2 {
		return domain.MemberSummary{}, domain.NewValidationError("la cuota mensual admite máximo 2 decimales")
	}

	rawPw := in.Password
	if rawPw == "" {
		buf := make([]byte, 18)
		if _, err := rand.Read(buf); err != nil {
			return domain.MemberSummary{}, fmt.Errorf("finance: generar contraseña inicial: %w", err)
		}
		rawPw = base64.RawURLEncoding.EncodeToString(buf)
	} else if err := validatePassword(rawPw); err != nil {
		return domain.MemberSummary{}, err
	}

	hash, err := s.hasher.Hash([]byte(rawPw))
	if err != nil {
		return domain.MemberSummary{}, fmt.Errorf("finance: hashear contraseña: %w", err)
	}

	return s.store.CreateMember(ctx, ports.CreateMemberParams{
		NumeroSocio:      socio,
		NombreCompleto:   name,
		Correo:           email,
		PasswordHash:     hash,
		CuotaMensualBase: in.CuotaMensualBase.Round(2),
	})
}

func (s *FinanceService) UpdateMember(ctx context.Context, claims *domain.AccessClaims, userID int32, cuota decimal.Decimal, activo bool) (domain.MemberSummary, error) {
	if err := requireAdmin(claims); err != nil {
		return domain.MemberSummary{}, err
	}
	if userID <= 0 {
		return domain.MemberSummary{}, domain.NewValidationError("id_usuario inválido")
	}
	if !cuota.IsPositive() {
		return domain.MemberSummary{}, domain.NewValidationError("la cuota mensual debe ser mayor a cero")
	}
	if cuota.Exponent() < -2 {
		return domain.MemberSummary{}, domain.NewValidationError("la cuota mensual admite máximo 2 decimales")
	}
	return s.store.UpdateMember(ctx, ports.UpdateMemberParams{
		UserID:           userID,
		CuotaMensualBase: cuota.Round(2),
		Activo:           activo,
	})
}

// --- Estados de cuenta (con protección anti-IDOR) ---

func (s *FinanceService) GetMyStatement(ctx context.Context, claims *domain.AccessClaims) (domain.MemberStatement, error) {
	if claims == nil {
		return domain.MemberStatement{}, domain.ErrInvalidCredentials
	}
	if claims.Role != domain.RoleMember {
		return domain.MemberStatement{}, domain.ErrForbidden
	}
	return s.buildStatement(ctx, claims.UserID)
}

func (s *FinanceService) GetMemberStatement(ctx context.Context, claims *domain.AccessClaims, memberID int32) (domain.MemberStatement, error) {
	if claims == nil {
		return domain.MemberStatement{}, domain.ErrInvalidCredentials
	}
	if claims.Role == domain.RoleMember && memberID != claims.UserID {
		return domain.MemberStatement{}, domain.ErrForbidden
	}
	if claims.Role != domain.RoleAdmin && claims.Role != domain.RoleMember {
		return domain.MemberStatement{}, domain.ErrForbidden
	}
	if memberID <= 0 {
		return domain.MemberStatement{}, domain.NewValidationError("id_usuario inválido")
	}
	return s.buildStatement(ctx, memberID)
}

func (s *FinanceService) buildStatement(ctx context.Context, userID int32) (domain.MemberStatement, error) {
	member, err := s.store.GetMemberSummary(ctx, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.MemberStatement{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.MemberStatement{}, err
	}
	charges, err := s.store.ListCharges(ctx, &userID)
	if err != nil {
		return domain.MemberStatement{}, err
	}
	payments, err := s.store.ListPayments(ctx, &userID)
	if err != nil {
		return domain.MemberStatement{}, err
	}
	charged := decimal.Zero
	paid := decimal.Zero
	balance := decimal.Zero
	for _, c := range charges {
		charged = charged.Add(c.MontoTotal)
		paid = paid.Add(c.MontoPagado)
		balance = balance.Add(c.SaldoPendiente)
	}
	return domain.MemberStatement{
		Member:   member,
		Charges:  charges,
		Payments: payments,
		Charged:  charged,
		Paid:     paid,
		Balance:  balance,
	}, nil
}

// --- Cargos ---

func (s *FinanceService) ListCharges(ctx context.Context, claims *domain.AccessClaims) ([]domain.Charge, error) {
	if err := requireAdmin(claims); err != nil {
		return nil, err
	}
	return s.store.ListCharges(ctx, nil)
}

func (s *FinanceService) PreviewMonthlyCharges(ctx context.Context, claims *domain.AccessClaims, period string) (domain.MonthlyPreview, error) {
	if err := requireAdmin(claims); err != nil {
		return domain.MonthlyPreview{}, err
	}
	mes, anio, err := parsePeriod(period)
	if err != nil {
		return domain.MonthlyPreview{}, err
	}
	return s.store.PreviewMonthlyCharges(ctx, mes, anio)
}

func (s *FinanceService) GenerateMonthlyCharges(ctx context.Context, claims *domain.AccessClaims, period, dueDateStr string) ([]domain.Charge, error) {
	if err := requireAdmin(claims); err != nil {
		return nil, err
	}
	mes, anio, err := parsePeriod(period)
	if err != nil {
		return nil, err
	}
	dueDate, err := parseDate(dueDateStr, "fecha de vencimiento")
	if err != nil {
		return nil, err
	}
	issuedAt := time.Date(int(anio), time.Month(mes), 1, 0, 0, 0, 0, time.UTC)
	if dueDate.Before(issuedAt) {
		return nil, domain.NewValidationError("el vencimiento no puede ser anterior al inicio del periodo")
	}

	preview, err := s.store.PreviewMonthlyCharges(ctx, mes, anio)
	if err != nil {
		return nil, err
	}
	if preview.TargetsCount == 0 {
		return nil, domain.NewValidationError("todos los miembros activos ya tienen cuota para este periodo")
	}

	concepto := fmt.Sprintf("Cuota ordinaria %s %d", monthNamesES[mes-1], anio)
	return s.store.GenerateMonthlyCharges(ctx, ports.CreateMonthlyChargesParams{
		PeriodoMes:       mes,
		PeriodoAnio:      anio,
		Concepto:         concepto,
		FechaEmision:     issuedAt,
		FechaVencimiento: dueDate,
	})
}

type CreateExtraordinaryInput struct {
	Concepto         string
	Categoria        string
	MontoTotal       decimal.Decimal
	FechaEmision     string
	FechaVencimiento string
	TargetUserID     *int32
}

func (s *FinanceService) CreateExtraordinaryCharges(ctx context.Context, claims *domain.AccessClaims, in CreateExtraordinaryInput) ([]domain.Charge, error) {
	if err := requireAdmin(claims); err != nil {
		return nil, err
	}
	concept := strings.TrimSpace(in.Concepto)
	cat := strings.TrimSpace(in.Categoria)
	if len([]rune(concept)) < 3 {
		return nil, domain.NewValidationError("describe el concepto del cargo (mínimo 3 caracteres)")
	}
	if cat == "" {
		cat = "Otro"
	}
	if !in.MontoTotal.IsPositive() || in.MontoTotal.Exponent() < -2 {
		return nil, domain.NewValidationError("el monto debe ser mayor a cero con máximo 2 decimales")
	}
	issued, err := parseDate(in.FechaEmision, "fecha de emisión")
	if err != nil {
		return nil, err
	}
	due, err := parseDate(in.FechaVencimiento, "fecha de vencimiento")
	if err != nil {
		return nil, err
	}
	if due.Before(issued) {
		return nil, domain.NewValidationError("el vencimiento no puede ser anterior a la emisión")
	}
	if in.TargetUserID != nil && *in.TargetUserID <= 0 {
		return nil, domain.NewValidationError("miembro destino inválido")
	}

	created, err := s.store.CreateExtraordinaryCharges(ctx, ports.CreateExtraordinaryChargeParams{
		Concepto:         concept,
		Categoria:        cat,
		MontoTotal:       in.MontoTotal.Round(2),
		FechaEmision:     issued,
		FechaVencimiento: due,
		TargetUserID:     in.TargetUserID,
	})
	if err != nil {
		return nil, err
	}
	if len(created) == 0 {
		return nil, domain.NewValidationError("no hay miembros destino válidos para asignar el cargo")
	}
	return created, nil
}

// --- Pagos (ACID) ---

func (s *FinanceService) ListPayments(ctx context.Context, claims *domain.AccessClaims) ([]domain.Payment, error) {
	if err := requireAdmin(claims); err != nil {
		return nil, err
	}
	return s.store.ListPayments(ctx, nil)
}

func (s *FinanceService) ListMyPayments(ctx context.Context, claims *domain.AccessClaims) ([]domain.Payment, error) {
	if claims == nil {
		return nil, domain.ErrInvalidCredentials
	}
	if claims.Role != domain.RoleMember {
		return nil, domain.ErrForbidden
	}
	uid := claims.UserID
	return s.store.ListPayments(ctx, &uid)
}

type RegisterPaymentInput struct {
	UserID             int32
	MontoTotalRecibido decimal.Decimal
	MetodoPago         domain.PaymentMethod
	Referencia         string
	Detalles           []ports.PaymentDetailInput
}

func (s *FinanceService) RegisterPayment(ctx context.Context, claims *domain.AccessClaims, in RegisterPaymentInput) (domain.Payment, error) {
	if err := requireAdmin(claims); err != nil {
		return domain.Payment{}, err
	}
	if in.UserID <= 0 {
		return domain.Payment{}, domain.NewValidationError("id_usuario inválido")
	}
	if !in.MetodoPago.Valid() {
		return domain.Payment{}, domain.NewValidationError("método de pago inválido (usa EFECTIVO, TRANSFERENCIA o TARJETA)")
	}
	ref := strings.TrimSpace(in.Referencia)
	if in.MetodoPago != domain.PaymentMethodCash && len([]rune(ref)) < 3 {
		return domain.Payment{}, domain.NewValidationError("captura la referencia del pago (SPEI, autorización, etc.)")
	}
	if ref == "" && in.MetodoPago == domain.PaymentMethodCash {
		ref = "Caja 01"
	}
	if len(in.Detalles) == 0 {
		return domain.Payment{}, domain.NewValidationError("debes incluir al menos un cargo en detalles")
	}

	seen := make(map[int32]struct{}, len(in.Detalles))
	sum := decimal.Zero
	cleanDetails := make([]ports.PaymentDetailInput, 0, len(in.Detalles))
	for _, d := range in.Detalles {
		if d.ChargeID <= 0 {
			return domain.Payment{}, domain.NewValidationError("id_cargo inválido en detalles")
		}
		if _, dup := seen[d.ChargeID]; dup {
			return domain.Payment{}, domain.NewValidationError("no repitas el mismo id_cargo en un mismo pago")
		}
		seen[d.ChargeID] = struct{}{}
		if !d.MontoAbonado.IsPositive() || d.MontoAbonado.Exponent() < -2 {
			return domain.Payment{}, domain.NewValidationError("cada monto abonado debe ser mayor a cero con máximo 2 decimales")
		}
		rounded := d.MontoAbonado.Round(2)
		sum = sum.Add(rounded)
		cleanDetails = append(cleanDetails, ports.PaymentDetailInput{
			ChargeID:     d.ChargeID,
			MontoAbonado: rounded,
		})
	}

	total := in.MontoTotalRecibido
	if total.IsZero() {
		total = sum
	} else {
		if !total.IsPositive() || total.Exponent() < -2 {
			return domain.Payment{}, domain.NewValidationError("monto_total_recibido inválido")
		}
		total = total.Round(2)
		if !total.Equal(sum) {
			return domain.Payment{}, domain.ErrInvalidPaymentDetails
		}
	}

	return s.store.RegisterPaymentTx(ctx, ports.RegisterPaymentParams{
		UserID:             in.UserID,
		RegisteredByID:     claims.UserID,
		MontoTotalRecibido: total,
		MetodoPago:         in.MetodoPago,
		Referencia:         ref,
		FechaPago:          s.now(),
		Detalles:           cleanDetails,
	})
}

// --- Egresos (ACID) ---

type ExpenseListResult struct {
	GlobalBalance domain.GlobalBalance `json:"global"`
	Expenses      []domain.Expense     `json:"expenses"`
}

func (s *FinanceService) ListExpenses(ctx context.Context, claims *domain.AccessClaims) (ExpenseListResult, error) {
	if err := requireAdmin(claims); err != nil {
		return ExpenseListResult{}, err
	}
	bal, err := s.store.GetGlobalBalance(ctx)
	if err != nil {
		return ExpenseListResult{}, err
	}
	items, err := s.store.ListExpenses(ctx)
	if err != nil {
		return ExpenseListResult{}, err
	}
	return ExpenseListResult{GlobalBalance: bal, Expenses: items}, nil
}

type RegisterExpenseInput struct {
	Concepto       string
	Categoria      string
	Monto          decimal.Decimal
	FechaEgreso    string
	ComprobanteRef string
	MetodoPago     domain.PaymentMethod
}

func (s *FinanceService) RegisterExpense(ctx context.Context, claims *domain.AccessClaims, in RegisterExpenseInput) (domain.Expense, error) {
	if err := requireAdmin(claims); err != nil {
		return domain.Expense{}, err
	}
	concept := strings.TrimSpace(in.Concepto)
	cat := strings.TrimSpace(in.Categoria)
	ref := strings.TrimSpace(in.ComprobanteRef)

	if len([]rune(concept)) < 3 {
		return domain.Expense{}, domain.NewValidationError("describe el concepto del egreso")
	}
	if cat == "" {
		return domain.Expense{}, domain.NewValidationError("selecciona la categoría del egreso")
	}
	if len([]rune(ref)) < 2 {
		return domain.Expense{}, domain.NewValidationError("captura el folio o comprobante")
	}
	if !in.Monto.IsPositive() || in.Monto.Exponent() < -2 {
		return domain.Expense{}, domain.NewValidationError("el monto debe ser mayor a cero con máximo 2 decimales")
	}
	method := in.MetodoPago
	if method == "" {
		method = domain.PaymentMethodTransfer
	}
	if !method.Valid() {
		return domain.Expense{}, domain.NewValidationError("método de pago inválido")
	}

	expDate, err := parseDate(in.FechaEgreso, "fecha del egreso")
	if err != nil {
		return domain.Expense{}, err
	}
	todayStr := s.now().Format("2006-01-02")
	if expDate.Format("2006-01-02") > todayStr {
		return domain.Expense{}, domain.NewValidationError("la fecha del egreso no puede ser futura")
	}
	// Si es el día de hoy conservamos la hora actual para orden cronológico; si es
	// un día anterior fijamos mediodía UTC/local para preservar la fecha exacta.
	now := s.now()
	var fechaTS time.Time
	if expDate.Format("2006-01-02") == todayStr {
		fechaTS = now
	} else {
		fechaTS = time.Date(expDate.Year(), expDate.Month(), expDate.Day(), 12, 0, 0, 0, now.Location())
	}

	return s.store.RegisterExpenseTx(ctx, ports.RegisterExpenseParams{
		RegisteredByID: claims.UserID,
		Concepto:       concept,
		Categoria:      cat,
		Monto:          in.Monto.Round(2),
		FechaEgreso:    fechaTS,
		ComprobanteRef: ref,
		MetodoPago:     method,
	})
}

// --- Dashboard y Cortes de Caja ---

func (s *FinanceService) GetDashboard(ctx context.Context, claims *domain.AccessClaims) (domain.DashboardSummary, error) {
	if err := requireAdmin(claims); err != nil {
		return domain.DashboardSummary{}, err
	}
	global, err := s.store.GetGlobalBalance(ctx)
	if err != nil {
		return domain.DashboardSummary{}, err
	}

	now := s.now()
	months := make([]string, 6)
	for i := 0; i < 6; i++ {
		t := time.Date(now.Year(), now.Month()-time.Month(5-i), 1, 0, 0, 0, 0, time.UTC)
		months[i] = t.Format("2006-01")
	}
	flow, err := s.store.GetMonthlyFlow(ctx, months)
	if err != nil {
		return domain.DashboardSummary{}, err
	}
	stats, err := s.store.GetMonthChargeStats(ctx, int16(now.Month()), int16(now.Year()))
	if err != nil {
		return domain.DashboardSummary{}, err
	}
	recent, err := s.store.ListRecentMovements(ctx, 8)
	if err != nil {
		return domain.DashboardSummary{}, err
	}

	return domain.DashboardSummary{
		Global:          global,
		MonthlyFlow:     flow,
		CurrentMonth:    stats,
		RecentMovements: recent,
	}, nil
}

func (s *FinanceService) CalculateCashCut(ctx context.Context, claims *domain.AccessClaims, startStr, endStr string) (domain.CashCutCalculation, error) {
	if err := requireAdmin(claims); err != nil {
		return domain.CashCutCalculation{}, err
	}
	start, end, err := s.validateCutRange(startStr, endStr)
	if err != nil {
		return domain.CashCutCalculation{}, err
	}
	return s.store.CalculateCashCut(ctx, start, end)
}

func (s *FinanceService) SaveCashCut(ctx context.Context, claims *domain.AccessClaims, startStr, endStr, notes string) (domain.CashCutRecord, error) {
	if err := requireAdmin(claims); err != nil {
		return domain.CashCutRecord{}, err
	}
	start, end, err := s.validateCutRange(startStr, endStr)
	if err != nil {
		return domain.CashCutRecord{}, err
	}
	return s.store.SaveCashCutTx(ctx, ports.SaveCashCutParams{
		RegisteredByID: claims.UserID,
		FechaInicio:    start,
		FechaFin:       end,
		Observaciones:  strings.TrimSpace(notes),
		FechaCierre:    s.now(),
	})
}

func (s *FinanceService) ListCashCuts(ctx context.Context, claims *domain.AccessClaims) ([]domain.CashCutRecord, error) {
	if err := requireAdmin(claims); err != nil {
		return nil, err
	}
	return s.store.ListCashCuts(ctx)
}

func (s *FinanceService) validateCutRange(startStr, endStr string) (time.Time, time.Time, error) {
	start, err := parseDate(startStr, "fecha inicial")
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	end, err := parseDate(endStr, "fecha final")
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	if start.After(end) {
		return time.Time{}, time.Time{}, domain.NewValidationError("la fecha inicial no puede ser posterior a la final")
	}
	todayStr := s.now().Format("2006-01-02")
	if end.Format("2006-01-02") > todayStr {
		return time.Time{}, time.Time{}, domain.NewValidationError("la fecha final no puede ser posterior a hoy")
	}
	return start, end, nil
}

func parsePeriod(period string) (int16, int16, error) {
	t, err := time.Parse("2006-01", strings.TrimSpace(period))
	if err != nil {
		return 0, 0, domain.NewValidationError("periodo inválido (usa formato YYYY-MM)")
	}
	if t.Year() < 2000 {
		return 0, 0, domain.NewValidationError("el año del periodo debe ser >= 2000")
	}
	return int16(t.Month()), int16(t.Year()), nil
}

func parseDate(raw, label string) (time.Time, error) {
	t, err := time.Parse("2006-01-02", strings.TrimSpace(raw))
	if err != nil {
		return time.Time{}, domain.NewValidationError(fmt.Sprintf("%s inválida (usa formato YYYY-MM-DD)", label))
	}
	return t, nil
}
