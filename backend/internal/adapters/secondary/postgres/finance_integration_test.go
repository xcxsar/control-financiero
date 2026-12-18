//go:build integration

package postgres

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"control-financiero-backend/internal/core/domain"
	"control-financiero-backend/internal/core/ports"
)

// TestFinanceRepositoryIntegration ejerce las transacciones ACID y la función
// de corte de caja contra un PostgreSQL real. Solo corre con -tags=integration
// y TEST_DATABASE_URL apuntando a una base desechable terminada en "-test"
// (make test-db la crea, siembra y elimina automáticamente).
func TestFinanceRepositoryIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL no está definida; usa `make test-db`")
	}

	ctx := context.Background()
	db, err := Open(ctx, dsn, Options{})
	if err != nil {
		t.Fatalf("abrir base de pruebas: %v", err)
	}
	defer db.Close()

	var dbName string
	if err := db.QueryRowContext(ctx, `SELECT current_database()`).Scan(&dbName); err != nil {
		t.Fatalf("obtener nombre de base: %v", err)
	}
	if !strings.HasSuffix(dbName, "-test") {
		t.Fatalf("TEST_DATABASE_URL debe apuntar a una base de pruebas terminada en -test (actual: %s)", dbName)
	}

	if _, err := db.ExecContext(ctx, `TRUNCATE detalle_pagos, pagos, egresos, cortes_caja, cargos RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("limpiar datos de prueba: %v", err)
	}

	repo := NewFinanceRepository(db)

	var memberID, adminID int32
	if err := db.QueryRowContext(ctx, `SELECT id_usuario FROM usuarios WHERE numero_socio = '0001'`).Scan(&memberID); err != nil {
		t.Fatalf("miembro de prueba no encontrado: %v", err)
	}
	if err := db.QueryRowContext(ctx, `SELECT id_usuario FROM usuarios WHERE rol = 'ADMIN' ORDER BY id_usuario LIMIT 1`).Scan(&adminID); err != nil {
		t.Fatalf("administrador de prueba no encontrado: %v", err)
	}

	// Fechas civiles: el pago se sella con el reloj de la app (21:00 local) y
	// debe contar en el corte de ese mismo día aunque UTC ya sea el día siguiente.
	mazatlan := time.FixedZone("MZT", -7*60*60)
	issueDate := time.Date(2026, 12, 1, 0, 0, 0, 0, mazatlan)
	dueDate := time.Date(2026, 12, 10, 0, 0, 0, 0, mazatlan)

	if _, err := repo.GenerateMonthlyCharges(ctx, ports.CreateMonthlyChargesParams{
		PeriodoMes:       12,
		PeriodoAnio:      2026,
		Concepto:         "Cuota ordinaria dic 2026",
		FechaEmision:     issueDate,
		FechaVencimiento: dueDate,
	}); err != nil {
		t.Fatalf("generar cuotas: %v", err)
	}

	charge := chargeOfUser(t, ctx, repo, memberID)
	if !charge.SaldoPendiente.Equal(decimal.RequireFromString("650.00")) {
		t.Fatalf("saldo inicial del cargo = %s, esperado 650.00", charge.SaldoPendiente)
	}

	// Abono parcial de 100.00 a las 21:00 hora local del 13 de diciembre.
	if _, err := repo.RegisterPaymentTx(ctx, ports.RegisterPaymentParams{
		UserID:             memberID,
		RegisteredByID:     adminID,
		MontoTotalRecibido: decimal.RequireFromString("100.00"),
		MetodoPago:         domain.PaymentMethodCash,
		Referencia:         "Caja 01",
		FechaPago:          time.Date(2026, 12, 13, 21, 0, 0, 0, mazatlan),
		Detalles:           []ports.PaymentDetailInput{{ChargeID: charge.ID, MontoAbonado: decimal.RequireFromString("100.00")}},
	}); err != nil {
		t.Fatalf("abono parcial: %v", err)
	}

	charge = chargeOfUser(t, ctx, repo, memberID)
	if charge.Estatus != domain.ChargeStatusPartial || !charge.SaldoPendiente.Equal(decimal.RequireFromString("550.00")) {
		t.Fatalf("tras abono parcial: estatus=%s saldo=%s", charge.Estatus, charge.SaldoPendiente)
	}

	// Sobrepago: debe rechazarse sin alterar el cargo.
	if _, err := repo.RegisterPaymentTx(ctx, ports.RegisterPaymentParams{
		UserID:             memberID,
		RegisteredByID:     adminID,
		MontoTotalRecibido: decimal.RequireFromString("9999.00"),
		MetodoPago:         domain.PaymentMethodCash,
		Referencia:         "Caja 01",
		FechaPago:          time.Date(2026, 12, 13, 21, 30, 0, 0, mazatlan),
		Detalles:           []ports.PaymentDetailInput{{ChargeID: charge.ID, MontoAbonado: decimal.RequireFromString("9999.00")}},
	}); !errors.Is(err, domain.ErrExceedsBalance) {
		t.Fatalf("sobrepago: esperado ErrExceedsBalance, got %v", err)
	}

	// Liquidación del resto (550.00).
	if _, err := repo.RegisterPaymentTx(ctx, ports.RegisterPaymentParams{
		UserID:             memberID,
		RegisteredByID:     adminID,
		MontoTotalRecibido: decimal.RequireFromString("550.00"),
		MetodoPago:         domain.PaymentMethodTransfer,
		Referencia:         "SPEI 0001",
		FechaPago:          time.Date(2026, 12, 13, 22, 0, 0, 0, mazatlan),
		Detalles:           []ports.PaymentDetailInput{{ChargeID: charge.ID, MontoAbonado: decimal.RequireFromString("550.00")}},
	}); err != nil {
		t.Fatalf("liquidar cargo: %v", err)
	}

	charge = chargeOfUser(t, ctx, repo, memberID)
	if charge.Estatus != domain.ChargeStatusPaid || !charge.SaldoPendiente.IsZero() {
		t.Fatalf("tras liquidar: estatus=%s saldo=%s", charge.Estatus, charge.SaldoPendiente)
	}

	// Egreso del mismo día por 250.00.
	if _, err := repo.RegisterExpenseTx(ctx, ports.RegisterExpenseParams{
		RegisteredByID: adminID,
		Concepto:       "Energía eléctrica",
		Categoria:      "Servicios",
		Monto:          decimal.RequireFromString("250.00"),
		FechaEgreso:    time.Date(2026, 12, 13, 12, 0, 0, 0, mazatlan),
		ComprobanteRef: "FAC-001",
		MetodoPago:     domain.PaymentMethodTransfer,
	}); err != nil {
		t.Fatalf("registrar egreso: %v", err)
	}

	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC)
	cut, err := repo.CalculateCashCut(ctx, start, end)
	if err != nil {
		t.Fatalf("calcular corte: %v", err)
	}
	if !cut.SaldoInicial.IsZero() ||
		!cut.IngresosPeriodo.Equal(decimal.RequireFromString("650.00")) ||
		!cut.EgresosPeriodo.Equal(decimal.RequireFromString("250.00")) ||
		!cut.SaldoFinal.Equal(decimal.RequireFromString("400.00")) {
		t.Fatalf("corte del 13 de diciembre incorrecto: %+v", cut)
	}

	// Un corte que termina el día anterior no debe incluir los pagos de hoy.
	prevEnd := time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)
	prev, err := repo.CalculateCashCut(ctx, start, prevEnd)
	if err != nil {
		t.Fatalf("calcular corte previo: %v", err)
	}
	if !prev.IngresosPeriodo.IsZero() || !prev.SaldoInicial.IsZero() {
		t.Fatalf("corte del 12 de diciembre no debe incluir pagos del 13: %+v", prev)
	}

	// Guardar el cierre conserva una instantánea de los saldos calculados.
	saved, err := repo.SaveCashCutTx(ctx, ports.SaveCashCutParams{
		RegisteredByID: adminID,
		FechaInicio:    start,
		FechaFin:       end,
		Observaciones:  "cierre de prueba",
		FechaCierre:    time.Date(2026, 12, 13, 23, 46, 0, 0, mazatlan),
	})
	if err != nil {
		t.Fatalf("guardar corte: %v", err)
	}
	// El cierre conserva la fecha y hora local aunque en UTC ya sea el día siguiente.
	if got := saved.FechaCierre.Format("2006-01-02 15:04"); got != "2026-12-13 23:46" {
		t.Fatalf("fecha_cierre = %s, esperado 2026-12-13 23:46 (hora local)", got)
	}
	if !saved.SaldoFinal.Equal(decimal.RequireFromString("400.00")) || saved.ID == 0 {
		t.Fatalf("corte guardado incorrecto: %+v", saved)
	}

	cuts, err := repo.ListCashCuts(ctx)
	if err != nil {
		t.Fatalf("listar cortes: %v", err)
	}
	if len(cuts) != 1 || cuts[0].ID != saved.ID || !cuts[0].IngresosPeriodo.Equal(decimal.RequireFromString("650.00")) {
		t.Fatalf("cortes guardados inesperados: %+v", cuts)
	}
}

func chargeOfUser(t *testing.T, ctx context.Context, repo *FinanceRepository, userID int32) domain.Charge {
	t.Helper()
	charges, err := repo.ListCharges(ctx, &userID)
	if err != nil {
		t.Fatalf("listar cargos: %v", err)
	}
	if len(charges) != 1 {
		t.Fatalf("cargos del miembro = %d, esperado 1", len(charges))
	}
	return charges[0]
}
