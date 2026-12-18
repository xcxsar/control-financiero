package services

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"control-financiero-backend/internal/core/domain"
	"control-financiero-backend/internal/core/ports"
)

type fakeFinanceStore struct {
	members     map[int32]domain.MemberSummary
	charges     map[int32]domain.Charge
	payments    []domain.Payment
	expenses    []domain.Expense
	cuts        []domain.CashCutRecord
	nextID      int32
	now         time.Time
	lastPayment ports.RegisterPaymentParams
}

func newFakeFinanceStore() *fakeFinanceStore {
	m1 := domain.MemberSummary{
		ID:               2,
		NumeroSocio:      "0001",
		NombreCompleto:   "Paola García Félix",
		Correo:           "paola@correo.local",
		CuotaMensualBase: decimal.RequireFromString("650.00"),
		Activo:           true,
	}
	m2 := domain.MemberSummary{
		ID:               3,
		NumeroSocio:      "0002",
		NombreCompleto:   "Omar Del Angel Villa",
		Correo:           "omar@correo.local",
		CuotaMensualBase: decimal.RequireFromString("650.00"),
		Activo:           true,
	}
	c1 := domain.Charge{
		ID:             10,
		Folio:          "C-00010",
		UserID:         2,
		MemberNumber:   "0001",
		MemberName:     m1.NombreCompleto,
		TipoCargo:      domain.ChargeTypeMonthly,
		Concepto:       "Cuota ordinaria dic 2026",
		Categoria:      "Cuota mensual",
		MontoTotal:     decimal.RequireFromString("650.00"),
		MontoPagado:    decimal.Zero,
		SaldoPendiente: decimal.RequireFromString("650.00"),
		Estatus:        domain.ChargeStatusPending,
		FechaEmision:   "2026-12-01",
	}
	return &fakeFinanceStore{
		members: map[int32]domain.MemberSummary{2: m1, 3: m2},
		charges: map[int32]domain.Charge{10: c1},
		nextID:  100,
		now:     time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC),
	}
}

func (s *fakeFinanceStore) ListMembers(_ context.Context) ([]domain.MemberSummary, error) {
	out := make([]domain.MemberSummary, 0, len(s.members))
	for _, m := range s.members {
		out = append(out, m)
	}
	return out, nil
}

func (s *fakeFinanceStore) GetMemberSummary(_ context.Context, userID int32) (domain.MemberSummary, error) {
	m, ok := s.members[userID]
	if !ok {
		return domain.MemberSummary{}, sql.ErrNoRows
	}
	return m, nil
}

func (s *fakeFinanceStore) CreateMember(_ context.Context, arg ports.CreateMemberParams) (domain.MemberSummary, error) {
	s.nextID++
	num := arg.NumeroSocio
	if num == "" {
		num = "0099"
	}
	m := domain.MemberSummary{
		ID:               s.nextID,
		NumeroSocio:      num,
		NombreCompleto:   arg.NombreCompleto,
		Correo:           arg.Correo,
		CuotaMensualBase: arg.CuotaMensualBase,
		Activo:           true,
		FechaRegistro:    s.now,
	}
	s.members[m.ID] = m
	return m, nil
}

func (s *fakeFinanceStore) UpdateMember(_ context.Context, arg ports.UpdateMemberParams) (domain.MemberSummary, error) {
	m, ok := s.members[arg.UserID]
	if !ok {
		return domain.MemberSummary{}, domain.ErrNotFound
	}
	m.CuotaMensualBase = arg.CuotaMensualBase
	m.Activo = arg.Activo
	s.members[arg.UserID] = m
	return m, nil
}

func (s *fakeFinanceStore) ListCharges(_ context.Context, userID *int32) ([]domain.Charge, error) {
	out := make([]domain.Charge, 0)
	for _, c := range s.charges {
		if userID == nil || c.UserID == *userID {
			out = append(out, c)
		}
	}
	return out, nil
}

func (s *fakeFinanceStore) PreviewMonthlyCharges(_ context.Context, mes, anio int16) (domain.MonthlyPreview, error) {
	return domain.MonthlyPreview{
		Period:       "2026-12",
		TargetsCount: 1,
		SkippedCount: 1,
		TotalAmount:  decimal.RequireFromString("650.00"),
	}, nil
}

func (s *fakeFinanceStore) GenerateMonthlyCharges(_ context.Context, arg ports.CreateMonthlyChargesParams) ([]domain.Charge, error) {
	s.nextID++
	c := domain.Charge{
		ID:             s.nextID,
		Folio:          domain.FormatChargeFolio(s.nextID, domain.ChargeTypeMonthly),
		UserID:         3,
		TipoCargo:      domain.ChargeTypeMonthly,
		Concepto:       arg.Concepto,
		Categoria:      "Cuota mensual",
		PeriodoMes:     &arg.PeriodoMes,
		PeriodoAnio:    &arg.PeriodoAnio,
		MontoTotal:     decimal.RequireFromString("650.00"),
		SaldoPendiente: decimal.RequireFromString("650.00"),
		Estatus:        domain.ChargeStatusPending,
		FechaEmision:   arg.FechaEmision.Format("2006-01-02"),
	}
	s.charges[c.ID] = c
	return []domain.Charge{c}, nil
}

func (s *fakeFinanceStore) CreateExtraordinaryCharges(_ context.Context, arg ports.CreateExtraordinaryChargeParams) ([]domain.Charge, error) {
	s.nextID++
	uid := int32(2)
	if arg.TargetUserID != nil {
		uid = *arg.TargetUserID
	}
	c := domain.Charge{
		ID:             s.nextID,
		Folio:          domain.FormatChargeFolio(s.nextID, domain.ChargeTypeExtraordinary),
		UserID:         uid,
		TipoCargo:      domain.ChargeTypeExtraordinary,
		Concepto:       arg.Concepto,
		Categoria:      arg.Categoria,
		MontoTotal:     arg.MontoTotal,
		SaldoPendiente: arg.MontoTotal,
		Estatus:        domain.ChargeStatusPending,
		FechaEmision:   arg.FechaEmision.Format("2006-01-02"),
	}
	s.charges[c.ID] = c
	return []domain.Charge{c}, nil
}

func (s *fakeFinanceStore) ListPayments(_ context.Context, userID *int32) ([]domain.Payment, error) {
	out := make([]domain.Payment, 0)
	for _, p := range s.payments {
		if userID == nil || p.UserID == *userID {
			out = append(out, p)
		}
	}
	return out, nil
}

func (s *fakeFinanceStore) RegisterPaymentTx(_ context.Context, arg ports.RegisterPaymentParams) (domain.Payment, error) {
	s.lastPayment = arg
	for _, d := range arg.Detalles {
		c, ok := s.charges[d.ChargeID]
		if !ok {
			return domain.Payment{}, domain.ErrNotFound
		}
		if c.UserID != arg.UserID || !c.SaldoPendiente.IsPositive() {
			return domain.Payment{}, domain.ErrChargeNotPayable
		}
		if d.MontoAbonado.GreaterThan(c.SaldoPendiente) {
			return domain.Payment{}, domain.ErrExceedsBalance
		}
	}
	s.nextID++
	fechaPago := arg.FechaPago
	if fechaPago.IsZero() {
		fechaPago = s.now
	}
	p := domain.Payment{
		ID:                 s.nextID,
		Recibo:             domain.FormatReceiptNumber(s.nextID),
		UserID:             arg.UserID,
		RegisteredByID:     arg.RegisteredByID,
		FechaPago:          fechaPago,
		MontoTotalRecibido: arg.MontoTotalRecibido,
		MetodoPago:         arg.MetodoPago,
		Referencia:         arg.Referencia,
	}
	for _, d := range arg.Detalles {
		c := s.charges[d.ChargeID]
		c.MontoPagado = c.MontoPagado.Add(d.MontoAbonado)
		c.SaldoPendiente = c.MontoTotal.Sub(c.MontoPagado)
		if c.SaldoPendiente.IsZero() {
			c.Estatus = domain.ChargeStatusPaid
		} else {
			c.Estatus = domain.ChargeStatusPartial
		}
		s.charges[d.ChargeID] = c
		p.Detalles = append(p.Detalles, domain.PaymentDetail{
			ID:           s.nextID + 1000,
			PaymentID:    p.ID,
			ChargeID:     d.ChargeID,
			ChargeFolio:  c.Folio,
			ChargeTitle:  c.Concepto,
			ChargeType:   c.TipoCargo,
			MontoAbonado: d.MontoAbonado,
		})
	}
	s.payments = append(s.payments, p)
	return p, nil
}

func (s *fakeFinanceStore) ListExpenses(_ context.Context) ([]domain.Expense, error) {
	return s.expenses, nil
}

func (s *fakeFinanceStore) RegisterExpenseTx(_ context.Context, arg ports.RegisterExpenseParams) (domain.Expense, error) {
	bal, _ := s.GetGlobalBalance(context.Background())
	if arg.Monto.GreaterThan(bal.SaldoAcumuladoGlobal) {
		return domain.Expense{}, domain.ErrInsufficientFunds
	}
	s.nextID++
	e := domain.Expense{
		ID:             s.nextID,
		RegisteredByID: arg.RegisteredByID,
		Concepto:       arg.Concepto,
		Categoria:      arg.Categoria,
		Monto:          arg.Monto,
		FechaEgreso:    arg.FechaEgreso,
		ComprobanteRef: arg.ComprobanteRef,
		MetodoPago:     arg.MetodoPago,
	}
	s.expenses = append(s.expenses, e)
	return e, nil
}

func (s *fakeFinanceStore) GetGlobalBalance(_ context.Context) (domain.GlobalBalance, error) {
	in := decimal.Zero
	for _, p := range s.payments {
		in = in.Add(p.MontoTotalRecibido)
	}
	out := decimal.Zero
	for _, e := range s.expenses {
		out = out.Add(e.Monto)
	}
	return domain.GlobalBalance{
		TotalIngresos:        in,
		TotalEgresos:         out,
		SaldoAcumuladoGlobal: in.Sub(out),
		PagosCount:           int64(len(s.payments)),
		EgresosCount:         int64(len(s.expenses)),
	}, nil
}

func (s *fakeFinanceStore) GetMonthlyFlow(_ context.Context, months []string) ([]domain.MonthlyFlowPoint, error) {
	out := make([]domain.MonthlyFlowPoint, len(months))
	for i, m := range months {
		out[i] = domain.MonthlyFlowPoint{Period: m, Income: decimal.Zero, Expense: decimal.Zero}
	}
	return out, nil
}

func (s *fakeFinanceStore) GetMonthChargeStats(_ context.Context, _, _ int16) (domain.MonthChargeStats, error) {
	return domain.MonthChargeStats{Period: "2026-12"}, nil
}

func (s *fakeFinanceStore) ListRecentMovements(_ context.Context, _ int) ([]domain.RecentMovement, error) {
	return nil, nil
}

func (s *fakeFinanceStore) CalculateCashCut(_ context.Context, startDate, endDate time.Time) (domain.CashCutCalculation, error) {
	startKey := startDate.Format("2006-01-02")
	endKey := endDate.Format("2006-01-02")

	prevIn, prevOut := decimal.Zero, decimal.Zero
	perIn, perOut := decimal.Zero, decimal.Zero
	for _, p := range s.payments {
		k := p.FechaPago.Format("2006-01-02")
		if k < startKey {
			prevIn = prevIn.Add(p.MontoTotalRecibido)
		} else if k <= endKey {
			perIn = perIn.Add(p.MontoTotalRecibido)
		}
	}
	for _, e := range s.expenses {
		k := e.FechaEgreso.Format("2006-01-02")
		if k < startKey {
			prevOut = prevOut.Add(e.Monto)
		} else if k <= endKey {
			perOut = perOut.Add(e.Monto)
		}
	}
	ini := prevIn.Sub(prevOut)
	return domain.CashCutCalculation{
		FechaInicio:     startKey,
		FechaFin:        endKey,
		SaldoInicial:    ini,
		IngresosPeriodo: perIn,
		EgresosPeriodo:  perOut,
		FlujoNeto:       perIn.Sub(perOut),
		SaldoFinal:      ini.Add(perIn).Sub(perOut),
	}, nil
}

func (s *fakeFinanceStore) SaveCashCutTx(_ context.Context, arg ports.SaveCashCutParams) (domain.CashCutRecord, error) {
	calc, _ := s.CalculateCashCut(context.Background(), arg.FechaInicio, arg.FechaFin)
	s.nextID++
	rec := domain.CashCutRecord{
		ID:              s.nextID,
		RegisteredByID:  arg.RegisteredByID,
		FechaInicio:     arg.FechaInicio,
		FechaFin:        arg.FechaFin,
		SaldoInicial:    calc.SaldoInicial,
		IngresosPeriodo: calc.IngresosPeriodo,
		EgresosPeriodo:  calc.EgresosPeriodo,
		SaldoFinal:      calc.SaldoFinal,
		FechaCierre:     arg.FechaCierre,
		Observaciones:   arg.Observaciones,
	}
	s.cuts = append(s.cuts, rec)
	return rec, nil
}

func (s *fakeFinanceStore) ListCashCuts(_ context.Context) ([]domain.CashCutRecord, error) {
	return s.cuts, nil
}

func TestFinanceRoleAndIDOREnforcement(t *testing.T) {
	store := newFakeFinanceStore()
	svc := NewFinanceService(store, &fakeHasher{})
	ctx := context.Background()

	memberClaims := &domain.AccessClaims{UserID: 2, Role: domain.RoleMember}
	adminClaims := &domain.AccessClaims{UserID: 1, Role: domain.RoleAdmin}

	// Miembro no puede listar miembros ni registrar gastos/pagos
	if _, err := svc.ListMembers(ctx, memberClaims); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("esperado ErrForbidden, got %v", err)
	}
	// Miembro no puede consultar estado de cuenta de otro miembro (anti-IDOR)
	if _, err := svc.GetMemberStatement(ctx, memberClaims, 3); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("esperado ErrForbidden por IDOR, got %v", err)
	}
	// Miembro sí puede consultar su propio estado de cuenta
	st, err := svc.GetMyStatement(ctx, memberClaims)
	if err != nil || st.Member.ID != 2 {
		t.Fatalf("GetMyStatement falló: %v", err)
	}
	// Admin no tiene estado de cuenta de miembro en /me/statement
	if _, err := svc.GetMyStatement(ctx, adminClaims); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("esperado ErrForbidden para ADMIN en GetMyStatement, got %v", err)
	}
}

func TestFinancePaymentsExpensesAndCashCutFormulas(t *testing.T) {
	store := newFakeFinanceStore()
	svc := NewFinanceService(store, &fakeHasher{})
	svc.now = func() time.Time { return store.now }
	ctx := context.Background()
	admin := &domain.AccessClaims{UserID: 1, Role: domain.RoleAdmin}

	// Pago previo en noviembre (para probar Saldo Inicial previo a Fecha X)
	store.payments = append(store.payments, domain.Payment{
		ID:                 1,
		UserID:             2,
		FechaPago:          time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC),
		MontoTotalRecibido: decimal.RequireFromString("1000.00"),
	})
	store.expenses = append(store.expenses, domain.Expense{
		ID:          1,
		FechaEgreso: time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC),
		Monto:       decimal.RequireFromString("250.00"),
	})

	// Suma de detalles distinta de monto_total_recibido -> ErrInvalidPaymentDetails
	_, err := svc.RegisterPayment(ctx, admin, RegisterPaymentInput{
		UserID:             2,
		MontoTotalRecibido: decimal.RequireFromString("500.00"),
		MetodoPago:         domain.PaymentMethodTransfer,
		Referencia:         "SPEI 123456",
		Detalles:           []ports.PaymentDetailInput{{ChargeID: 10, MontoAbonado: decimal.RequireFromString("300.00")}},
	})
	if !errors.Is(err, domain.ErrInvalidPaymentDetails) {
		t.Fatalf("esperado ErrInvalidPaymentDetails, got %v", err)
	}

	// Abono superior al saldo del cargo -> ErrExceedsBalance
	_, err = svc.RegisterPayment(ctx, admin, RegisterPaymentInput{
		UserID:             2,
		MontoTotalRecibido: decimal.RequireFromString("700.00"),
		MetodoPago:         domain.PaymentMethodCash,
		Detalles:           []ports.PaymentDetailInput{{ChargeID: 10, MontoAbonado: decimal.RequireFromString("700.00")}},
	})
	if !errors.Is(err, domain.ErrExceedsBalance) {
		t.Fatalf("esperado ErrExceedsBalance, got %v", err)
	}

	// Abono parcial válido de 300.00 en diciembre -> cargo queda PARCIAL (saldo 350.00)
	pay, err := svc.RegisterPayment(ctx, admin, RegisterPaymentInput{
		UserID:             2,
		MontoTotalRecibido: decimal.RequireFromString("300.00"),
		MetodoPago:         domain.PaymentMethodTransfer,
		Referencia:         "SPEI 999111",
		Detalles:           []ports.PaymentDetailInput{{ChargeID: 10, MontoAbonado: decimal.RequireFromString("300.00")}},
	})
	if err != nil {
		t.Fatalf("RegisterPayment válido falló: %v", err)
	}
	if pay.Recibo == "" || store.charges[10].Estatus != domain.ChargeStatusPartial {
		t.Fatalf("estado inesperado tras abono parcial: %+v", store.charges[10])
	}
	// El pago debe sellarse con el reloj de la aplicación (hora local), no con
	// NOW() de PostgreSQL, para que los cortes por fecha sean correctos.
	if !store.lastPayment.FechaPago.Equal(store.now) {
		t.Fatalf("FechaPago = %v, esperado reloj de la app %v", store.lastPayment.FechaPago, store.now)
	}

	// Saldo acumulado global actual = (1000 + 300) - 250 = 1050.00
	// Intentar egreso de 1100.00 -> ErrInsufficientFunds
	_, err = svc.RegisterExpense(ctx, admin, RegisterExpenseInput{
		Concepto:       "Compra mayor",
		Categoria:      "Mantenimiento",
		Monto:          decimal.RequireFromString("1100.00"),
		FechaEgreso:    "2026-12-10",
		ComprobanteRef: "FAC-100",
		MetodoPago:     domain.PaymentMethodTransfer,
	})
	if !errors.Is(err, domain.ErrInsufficientFunds) {
		t.Fatalf("esperado ErrInsufficientFunds, got %v", err)
	}

	// Egreso válido de 200.00 en diciembre
	_, err = svc.RegisterExpense(ctx, admin, RegisterExpenseInput{
		Concepto:       "Papelería",
		Categoria:      "Papelería",
		Monto:          decimal.RequireFromString("200.00"),
		FechaEgreso:    "2026-12-10",
		ComprobanteRef: "FAC-101",
		MetodoPago:     domain.PaymentMethodCash,
	})
	if err != nil {
		t.Fatalf("RegisterExpense válido falló: %v", err)
	}

	// Corte [2026-12-01, 2026-12-13]:
	// SaldoInicial (previo a 2026-12-01) = 1000 - 250 = 750.00
	// IngresosPeriodo = 300.00
	// EgresosPeriodo = 200.00
	// SaldoFinal = 750 + 300 - 200 = 850.00
	cut, err := svc.CalculateCashCut(ctx, admin, "2026-12-01", "2026-12-13")
	if err != nil {
		t.Fatalf("CalculateCashCut falló: %v", err)
	}
	if !cut.SaldoInicial.Equal(decimal.RequireFromString("750.00")) ||
		!cut.IngresosPeriodo.Equal(decimal.RequireFromString("300.00")) ||
		!cut.EgresosPeriodo.Equal(decimal.RequireFromString("200.00")) ||
		!cut.SaldoFinal.Equal(decimal.RequireFromString("850.00")) {
		t.Fatalf("fórmulas de corte incorrectas: %+v", cut)
	}

	// El cierre guardado se sella con el reloj de la aplicación (hora local),
	// no con NOW() de PostgreSQL, igual que pagos y egresos.
	saved, err := svc.SaveCashCut(ctx, admin, "2026-12-01", "2026-12-13", "cierre de prueba")
	if err != nil {
		t.Fatalf("SaveCashCut falló: %v", err)
	}
	if !saved.FechaCierre.Equal(store.now) {
		t.Fatalf("FechaCierre = %v, esperado reloj de la app %v", saved.FechaCierre, store.now)
	}
}
