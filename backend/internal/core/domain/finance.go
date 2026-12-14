package domain

import (
	"errors"
	"fmt"
	"time"

	"github.com/shopspring/decimal"
)

// ChargeType identifica el tipo de cargo asignado a un miembro.
type ChargeType string

const (
	ChargeTypeMonthly       ChargeType = "CUOTA_MENSUAL"
	ChargeTypeExtraordinary ChargeType = "EXTRAORDINARIO"
)

func (t ChargeType) Valid() bool {
	return t == ChargeTypeMonthly || t == ChargeTypeExtraordinary
}

// ChargeStatus identifica el estatus de pago de un cargo.
type ChargeStatus string

const (
	ChargeStatusPending ChargeStatus = "PENDIENTE"
	ChargeStatusPartial ChargeStatus = "PARCIAL"
	ChargeStatusPaid    ChargeStatus = "LIQUIDADO"
)

// PaymentMethod identifica el método de pago aceptado por metodo_pago_enum.
type PaymentMethod string

const (
	PaymentMethodCash     PaymentMethod = "EFECTIVO"
	PaymentMethodTransfer PaymentMethod = "TRANSFERENCIA"
	PaymentMethodCard     PaymentMethod = "TARJETA"
)

func (m PaymentMethod) Valid() bool {
	return m == PaymentMethodCash || m == PaymentMethodTransfer || m == PaymentMethodCard
}

// Errores de dominio financiero.
var (
	ErrDuplicateMember       = errors.New("miembro: el correo o número de socio ya existe")
	ErrInsufficientFunds     = errors.New("egreso: fondos insuficientes en el saldo acumulado global")
	ErrExceedsBalance        = errors.New("pago: el abono excede el saldo pendiente del cargo")
	ErrInvalidPaymentDetails = errors.New("pago: la suma de detalles no coincide con el monto total recibido")
	ErrChargeNotPayable      = errors.New("pago: el cargo no pertenece al miembro o ya está liquidado")
)

// FormatChargeFolio construye un folio legible determinista a partir de id_cargo.
func FormatChargeFolio(id int32, tipo ChargeType) string {
	prefix := "C"
	if tipo == ChargeTypeExtraordinary {
		prefix = "X"
	}
	return fmt.Sprintf("%s-%05d", prefix, id)
}

// FormatReceiptNumber construye el número de recibo determinista a partir de id_pago.
func FormatReceiptNumber(id int32) string {
	return fmt.Sprintf("R-%d", id)
}

// MemberSummary representa un miembro con su adeudo calculado.
type MemberSummary struct {
	ID               int32           `json:"id_usuario"`
	NumeroSocio      string          `json:"numero_socio"`
	NombreCompleto   string          `json:"nombre_completo"`
	Correo           string          `json:"correo"`
	CuotaMensualBase decimal.Decimal `json:"cuota_mensual_base"`
	Activo           bool            `json:"activo"`
	FechaRegistro    time.Time       `json:"fecha_registro"`
	AdeudoTotal      decimal.Decimal `json:"adeudo_total"`
}

// Charge representa un cargo con sus montos, estatus y datos del miembro.
type Charge struct {
	ID               int32           `json:"id_cargo"`
	Folio            string          `json:"folio"`
	UserID           int32           `json:"id_usuario"`
	MemberNumber     string          `json:"numero_socio"`
	MemberName       string          `json:"nombre_completo"`
	TipoCargo        ChargeType      `json:"tipo_cargo"`
	Concepto         string          `json:"concepto"`
	Categoria        string          `json:"categoria"`
	PeriodoMes       *int16          `json:"periodo_mes,omitempty"`
	PeriodoAnio      *int16          `json:"periodo_anio,omitempty"`
	MontoTotal       decimal.Decimal `json:"monto_total"`
	MontoPagado      decimal.Decimal `json:"monto_pagado"`
	SaldoPendiente   decimal.Decimal `json:"saldo_pendiente"`
	Estatus          ChargeStatus    `json:"estatus"`
	FechaEmision     string          `json:"fecha_emision"`
	FechaVencimiento *string         `json:"fecha_vencimiento,omitempty"`
}

// PaymentDetail representa la aplicación de un abono a un cargo específico.
type PaymentDetail struct {
	ID           int32           `json:"id_detalle"`
	PaymentID    int32           `json:"id_pago"`
	ChargeID     int32           `json:"id_cargo"`
	ChargeFolio  string          `json:"folio_cargo"`
	ChargeTitle  string          `json:"concepto"`
	ChargeType   ChargeType      `json:"tipo_cargo"`
	MontoAbonado decimal.Decimal `json:"monto_abonado"`
}

// Payment representa un recibo de ingreso junto con su detalle por cargo.
type Payment struct {
	ID                 int32           `json:"id_pago"`
	Recibo             string          `json:"recibo"`
	UserID             int32           `json:"id_usuario"`
	MemberNumber       string          `json:"numero_socio"`
	MemberName         string          `json:"nombre_completo"`
	RegisteredByID     int32           `json:"registrado_por"`
	RegisteredByName   string          `json:"registrado_por_nombre"`
	FechaPago          time.Time       `json:"fecha_pago"`
	MontoTotalRecibido decimal.Decimal `json:"monto_total_recibido"`
	MetodoPago         PaymentMethod   `json:"metodo_pago"`
	Referencia         string          `json:"referencia"`
	Detalles           []PaymentDetail `json:"detalles"`
}

// Expense representa un egreso operativo de la asociación.
type Expense struct {
	ID               int32           `json:"id_egreso"`
	RegisteredByID   int32           `json:"registrado_por"`
	RegisteredByName string          `json:"registrado_por_nombre"`
	Concepto         string          `json:"concepto"`
	Categoria        string          `json:"categoria"`
	Monto            decimal.Decimal `json:"monto"`
	FechaEgreso      time.Time       `json:"fecha_egreso"`
	ComprobanteRef   string          `json:"comprobante_ref"`
	MetodoPago       PaymentMethod   `json:"metodo_pago"`
}

// GlobalBalance representa vw_saldo_acumulado_global y contadores globales.
type GlobalBalance struct {
	TotalIngresos        decimal.Decimal `json:"total_ingresos"`
	TotalEgresos         decimal.Decimal `json:"total_egresos"`
	SaldoAcumuladoGlobal decimal.Decimal `json:"saldo_acumulado_global"`
	PagosCount           int64           `json:"pagos_count"`
	EgresosCount         int64           `json:"egresos_count"`
	AdeudoPorCobrar      decimal.Decimal `json:"adeudo_por_cobrar"`
	CargosAbiertosCount  int64           `json:"cargos_abiertos_count"`
}

// MonthlyFlowPoint resume ingresos y egresos de un mes YYYY-MM.
type MonthlyFlowPoint struct {
	Period  string          `json:"period"`
	Income  decimal.Decimal `json:"income"`
	Expense decimal.Decimal `json:"expense"`
}

// MonthChargeStats resume los cargos emitidos en el mes de referencia.
type MonthChargeStats struct {
	Period          string          `json:"period"`
	TotalCount      int64           `json:"total_count"`
	LiquidadoCount  int64           `json:"liquidado_count"`
	ParcialCount    int64           `json:"parcial_count"`
	PendienteCount  int64           `json:"pendiente_count"`
	PorCobrar       decimal.Decimal `json:"por_cobrar"`
}

// RecentMovement unifica ingresos y egresos recientes para el dashboard.
type RecentMovement struct {
	Key        string          `json:"key"`
	Kind       string          `json:"kind"` // "INGRESO" | "EGRESO"
	Timestamp  time.Time       `json:"fecha"`
	Concept    string          `json:"concepto"`
	Who        string          `json:"detalle"`
	MetodoPago PaymentMethod   `json:"metodo_pago"`
	Monto      decimal.Decimal `json:"monto"`
}

// DashboardSummary agrupa la información de la pantalla Balance General.
type DashboardSummary struct {
	Global             GlobalBalance      `json:"global"`
	MonthlyFlow        []MonthlyFlowPoint `json:"monthly_flow"`
	CurrentMonth       MonthChargeStats   `json:"current_month"`
	RecentMovements    []RecentMovement   `json:"recent_movements"`
}

// MonthlyPreview resume qué miembros recibirán cuota mensual.
type MonthlyPreview struct {
	Period       string          `json:"period"`
	TargetsCount int             `json:"targets_count"`
	SkippedCount int             `json:"skipped_count"`
	TotalAmount  decimal.Decimal `json:"total_amount"`
}

// CashCutGroup representa una fila agrupada en el corte de caja.
type CashCutGroup struct {
	Key    string          `json:"key"`
	Label  string          `json:"label"`
	Count  int64           `json:"count"`
	Amount decimal.Decimal `json:"amount"`
}

// CashCutIncomeLine representa un renglón de ingreso dentro de un corte de caja.
type CashCutIncomeLine struct {
	DetailID     int32           `json:"id_detalle"`
	PaymentID    int32           `json:"id_pago"`
	Recibo       string          `json:"recibo"`
	FechaPago    time.Time       `json:"fecha_pago"`
	MemberID     int32           `json:"id_usuario"`
	MemberNumber string          `json:"numero_socio"`
	MemberName   string          `json:"nombre_completo"`
	ChargeID     int32           `json:"id_cargo"`
	ChargeTitle  string          `json:"concepto"`
	ChargeType   ChargeType      `json:"tipo_cargo"`
	MetodoPago   PaymentMethod   `json:"metodo_pago"`
	Referencia   string          `json:"referencia"`
	Monto        decimal.Decimal `json:"monto"`
}

// CashCutCalculation representa el cálculo completo de un corte [start, end].
type CashCutCalculation struct {
	FechaInicio     string              `json:"fecha_inicio"`
	FechaFin        string              `json:"fecha_fin"`
	SaldoInicial    decimal.Decimal     `json:"saldo_inicial"`
	IngresosPeriodo decimal.Decimal     `json:"ingresos_periodo"`
	EgresosPeriodo  decimal.Decimal     `json:"egresos_periodo"`
	FlujoNeto       decimal.Decimal     `json:"flujo_neto"`
	SaldoFinal      decimal.Decimal     `json:"saldo_final"`
	Incomes         []CashCutIncomeLine `json:"incomes"`
	Expenses        []Expense           `json:"expenses"`
	ByMethod        []CashCutGroup      `json:"by_method"`
	ByType          []CashCutGroup      `json:"by_type"`
	ByCategory      []CashCutGroup      `json:"by_category"`
	ByMember        []CashCutGroup      `json:"by_member"`
	ByConcept       []CashCutGroup      `json:"by_concept"`
}

// CashCutRecord representa un cierre guardado en cortes_caja.
type CashCutRecord struct {
	ID               int32           `json:"id_corte"`
	RegisteredByID   int32           `json:"registrado_por"`
	RegisteredByName string          `json:"registrado_por_nombre"`
	FechaInicio      time.Time       `json:"fecha_inicio"`
	FechaFin         time.Time       `json:"fecha_fin"`
	SaldoInicial     decimal.Decimal `json:"saldo_inicial"`
	IngresosPeriodo  decimal.Decimal `json:"ingresos_periodo"`
	EgresosPeriodo   decimal.Decimal `json:"egresos_periodo"`
	SaldoFinal       decimal.Decimal `json:"saldo_final"`
	FechaCierre      time.Time       `json:"fecha_cierre"`
	Observaciones    string          `json:"observaciones"`
}

// MemberStatement contiene el estado de cuenta completo de un miembro.
type MemberStatement struct {
	Member   MemberSummary   `json:"member"`
	Charges  []Charge        `json:"charges"`
	Payments []Payment       `json:"payments"`
	Charged  decimal.Decimal `json:"total_cargado"`
	Paid     decimal.Decimal `json:"total_abonado"`
	Balance  decimal.Decimal `json:"saldo_pendiente"`
}
