package dto

import (
	"github.com/shopspring/decimal"

	"control-financiero-backend/internal/core/domain"
)

type CreateMemberRequest struct {
	NombreCompleto   string          `json:"nombre_completo"`
	Correo           string          `json:"correo"`
	NumeroSocio      string          `json:"numero_socio,omitempty"`
	Password         string          `json:"password,omitempty"`
	CuotaMensualBase decimal.Decimal `json:"cuota_mensual_base"`
}

type UpdateMemberRequest struct {
	CuotaMensualBase decimal.Decimal `json:"cuota_mensual_base"`
	Activo           bool            `json:"activo"`
}

type GenerateMonthlyRequest struct {
	Period           string `json:"period"` // YYYY-MM
	FechaVencimiento string `json:"fecha_vencimiento"`
}

type CreateExtraordinaryRequest struct {
	Concepto         string          `json:"concepto"`
	Categoria        string          `json:"categoria"`
	MontoTotal       decimal.Decimal `json:"monto_total"`
	FechaEmision     string          `json:"fecha_emision"`
	FechaVencimiento string          `json:"fecha_vencimiento"`
	TargetUserID     *int32          `json:"id_usuario"` // nil = todo el padrón activo
}

type PaymentDetailRequest struct {
	ChargeID     int32           `json:"id_cargo"`
	MontoAbonado decimal.Decimal `json:"monto_abonado"`
}

type RegisterPaymentRequest struct {
	UserID             int32                  `json:"id_usuario"`
	MontoTotalRecibido decimal.Decimal        `json:"monto_total_recibido"`
	MetodoPago         domain.PaymentMethod   `json:"metodo_pago"`
	Referencia         string                 `json:"referencia"`
	Detalles           []PaymentDetailRequest `json:"detalles"`
}

type RegisterExpenseRequest struct {
	Concepto       string               `json:"concepto"`
	Categoria      string               `json:"categoria"`
	Monto          decimal.Decimal      `json:"monto"`
	FechaEgreso    string               `json:"fecha_egreso"`
	ComprobanteRef string               `json:"comprobante_ref"`
	MetodoPago     domain.PaymentMethod `json:"metodo_pago"`
}

type SaveCashCutRequest struct {
	FechaInicio   string `json:"fecha_inicio"`
	FechaFin      string `json:"fecha_fin"`
	Observaciones string `json:"observaciones,omitempty"`
}
