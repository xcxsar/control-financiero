package ports

import (
	"context"
	"time"

	"github.com/shopspring/decimal"

	"control-financiero-backend/internal/core/domain"
)

// CreateMemberParams define los datos para dar de alta un miembro.
type CreateMemberParams struct {
	NumeroSocio      string
	NombreCompleto   string
	Correo           string
	PasswordHash     string
	CuotaMensualBase decimal.Decimal
}

// UpdateMemberParams define los campos editables de un miembro.
type UpdateMemberParams struct {
	UserID           int32
	CuotaMensualBase decimal.Decimal
	Activo           bool
}

// CreateMonthlyChargesParams define el lote de cuotas ordinarias.
type CreateMonthlyChargesParams struct {
	PeriodoMes       int16
	PeriodoAnio      int16
	Concepto         string
	FechaEmision     time.Time
	FechaVencimiento time.Time
}

// CreateExtraordinaryChargeParams define la emisión de cargos extraordinarios.
type CreateExtraordinaryChargeParams struct {
	Concepto         string
	Categoria        string
	MontoTotal       decimal.Decimal
	FechaEmision     time.Time
	FechaVencimiento time.Time
	TargetUserID     *int32 // nil = todo el padrón activo (MIEMBRO)
}

// PaymentDetailInput representa un abono aplicado a un cargo.
type PaymentDetailInput struct {
	ChargeID     int32
	MontoAbonado decimal.Decimal
}

// RegisterPaymentParams define un pago con sus detalles dentro de una transacción ACID.
// FechaPago se captura con el reloj de la aplicación (hora local de la
// asociación) para que los cortes por fecha no dependan de la zona horaria
// del servidor de base de datos.
type RegisterPaymentParams struct {
	UserID             int32
	RegisteredByID     int32
	MontoTotalRecibido decimal.Decimal
	MetodoPago         domain.PaymentMethod
	Referencia         string
	FechaPago          time.Time
	Detalles           []PaymentDetailInput
}

// RegisterExpenseParams define un egreso dentro de una transacción ACID.
type RegisterExpenseParams struct {
	RegisteredByID int32
	Concepto       string
	Categoria      string
	Monto          decimal.Decimal
	FechaEgreso    time.Time
	ComprobanteRef string
	MetodoPago     domain.PaymentMethod
}

// SaveCashCutParams define el guardado de un cierre en cortes_caja.
type SaveCashCutParams struct {
	RegisteredByID int32
	FechaInicio    time.Time
	FechaFin       time.Time
	Observaciones  string
	// FechaCierre se sella con el reloj de la aplicación (hora local), igual que
	// pagos y egresos, para no mezclarlo con NOW() de PostgreSQL (UTC).
	FechaCierre time.Time
}

// FinanceStore define el contrato de persistencia y transacciones ACID del módulo financiero.
type FinanceStore interface {
	// Miembros
	ListMembers(ctx context.Context) ([]domain.MemberSummary, error)
	GetMemberSummary(ctx context.Context, userID int32) (domain.MemberSummary, error)
	CreateMember(ctx context.Context, arg CreateMemberParams) (domain.MemberSummary, error)
	UpdateMember(ctx context.Context, arg UpdateMemberParams) (domain.MemberSummary, error)

	// Cargos
	ListCharges(ctx context.Context, userID *int32) ([]domain.Charge, error)
	PreviewMonthlyCharges(ctx context.Context, mes, anio int16) (domain.MonthlyPreview, error)
	GenerateMonthlyCharges(ctx context.Context, arg CreateMonthlyChargesParams) ([]domain.Charge, error)
	CreateExtraordinaryCharges(ctx context.Context, arg CreateExtraordinaryChargeParams) ([]domain.Charge, error)

	// Pagos (ACID)
	ListPayments(ctx context.Context, userID *int32) ([]domain.Payment, error)
	RegisterPaymentTx(ctx context.Context, arg RegisterPaymentParams) (domain.Payment, error)

	// Egresos (ACID)
	ListExpenses(ctx context.Context) ([]domain.Expense, error)
	RegisterExpenseTx(ctx context.Context, arg RegisterExpenseParams) (domain.Expense, error)

	// Dashboard y Cortes de Caja
	GetGlobalBalance(ctx context.Context) (domain.GlobalBalance, error)
	GetMonthlyFlow(ctx context.Context, months []string) ([]domain.MonthlyFlowPoint, error)
	GetMonthChargeStats(ctx context.Context, mes, anio int16) (domain.MonthChargeStats, error)
	ListRecentMovements(ctx context.Context, limit int) ([]domain.RecentMovement, error)
	CalculateCashCut(ctx context.Context, startDate, endDate time.Time) (domain.CashCutCalculation, error)
	SaveCashCutTx(ctx context.Context, arg SaveCashCutParams) (domain.CashCutRecord, error)
	ListCashCuts(ctx context.Context) ([]domain.CashCutRecord, error)
}
