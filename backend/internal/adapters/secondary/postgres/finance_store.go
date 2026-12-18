package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"control-financiero-backend/internal/core/domain"
	"control-financiero-backend/internal/core/ports"
)

const (
	lockKeyExpense   int64 = 7001
	lockKeyMemberSeq int64 = 7002
	lockKeyMonthly   int64 = 7003
)

// FinanceRepository implementa ports.FinanceStore sobre PostgreSQL con
// transacciones ACID y bloqueos explícitos.
type FinanceRepository struct {
	db *sql.DB
}

// NewFinanceRepository crea un FinanceRepository.
func NewFinanceRepository(db *sql.DB) *FinanceRepository {
	return &FinanceRepository{db: db}
}

// --- Miembros ---

func (r *FinanceRepository) ListMembers(ctx context.Context) ([]domain.MemberSummary, error) {
	const q = `
		SELECT
			u.id_usuario,
			COALESCE(u.numero_socio, ''),
			u.nombre_completo,
			u.correo,
			u.cuota_mensual_base,
			u.activo,
			u.fecha_registro,
			COALESCE(SUM(c.saldo_pendiente), 0.00) AS adeudo_total
		FROM usuarios u
		LEFT JOIN cargos c ON c.id_usuario = u.id_usuario
		WHERE u.rol = 'MIEMBRO'
		GROUP BY u.id_usuario
		ORDER BY COALESCE(u.numero_socio, '') ASC, u.id_usuario ASC`
	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("postgres: listar miembros: %w", err)
	}
	defer rows.Close()

	out := make([]domain.MemberSummary, 0)
	for rows.Next() {
		var m domain.MemberSummary
		if err := rows.Scan(
			&m.ID, &m.NumeroSocio, &m.NombreCompleto, &m.Correo,
			&m.CuotaMensualBase, &m.Activo, &m.FechaRegistro, &m.AdeudoTotal,
		); err != nil {
			return nil, fmt.Errorf("postgres: escanear miembro: %w", err)
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *FinanceRepository) GetMemberSummary(ctx context.Context, userID int32) (domain.MemberSummary, error) {
	const q = `
		SELECT
			u.id_usuario,
			COALESCE(u.numero_socio, ''),
			u.nombre_completo,
			u.correo,
			u.cuota_mensual_base,
			u.activo,
			u.fecha_registro,
			COALESCE(SUM(c.saldo_pendiente), 0.00) AS adeudo_total
		FROM usuarios u
		LEFT JOIN cargos c ON c.id_usuario = u.id_usuario
		WHERE u.id_usuario = $1 AND u.rol = 'MIEMBRO'
		GROUP BY u.id_usuario`
	var m domain.MemberSummary
	err := r.db.QueryRowContext(ctx, q, userID).Scan(
		&m.ID, &m.NumeroSocio, &m.NombreCompleto, &m.Correo,
		&m.CuotaMensualBase, &m.Activo, &m.FechaRegistro, &m.AdeudoTotal,
	)
	return m, err
}

func (r *FinanceRepository) CreateMember(ctx context.Context, arg ports.CreateMemberParams) (domain.MemberSummary, error) {
	var out domain.MemberSummary
	err := RunInTx(ctx, r.db, nil, func(tx *sql.Tx) error {
		socio := arg.NumeroSocio
		if socio == "" {
			if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, lockKeyMemberSeq); err != nil {
				return fmt.Errorf("postgres: lock secuencia socio: %w", err)
			}
			const nextQ = `
				SELECT LPAD((COALESCE(MAX(CASE WHEN numero_socio ~ '^[0-9]+$' THEN numero_socio::int END), 0) + 1)::text, 4, '0')
				FROM usuarios`
			if err := tx.QueryRowContext(ctx, nextQ).Scan(&socio); err != nil {
				return fmt.Errorf("postgres: siguiente numero_socio: %w", err)
			}
		}

		const insQ = `
			INSERT INTO usuarios (numero_socio, nombre_completo, correo, password_hash, rol, cuota_mensual_base, activo)
			VALUES ($1, $2, LOWER($3), $4, 'MIEMBRO', $5, TRUE)
			RETURNING id_usuario, COALESCE(numero_socio, ''), nombre_completo, correo, cuota_mensual_base, activo, fecha_registro`
		err := tx.QueryRowContext(ctx, insQ, socio, arg.NombreCompleto, arg.Correo, arg.PasswordHash, arg.CuotaMensualBase).Scan(
			&out.ID, &out.NumeroSocio, &out.NombreCompleto, &out.Correo,
			&out.CuotaMensualBase, &out.Activo, &out.FechaRegistro,
		)
		if err != nil {
			if IsUniqueViolation(err) {
				return domain.ErrDuplicateMember
			}
			return fmt.Errorf("postgres: insertar miembro: %w", err)
		}
		out.AdeudoTotal = decimal.Zero
		return nil
	})
	return out, err
}

func (r *FinanceRepository) UpdateMember(ctx context.Context, arg ports.UpdateMemberParams) (domain.MemberSummary, error) {
	var out domain.MemberSummary
	err := RunInTx(ctx, r.db, nil, func(tx *sql.Tx) error {
		const updQ = `
			UPDATE usuarios
			SET cuota_mensual_base = $2, activo = $3
			WHERE id_usuario = $1 AND rol = 'MIEMBRO'
			RETURNING id_usuario, COALESCE(numero_socio, ''), nombre_completo, correo, cuota_mensual_base, activo, fecha_registro`
		err := tx.QueryRowContext(ctx, updQ, arg.UserID, arg.CuotaMensualBase, arg.Activo).Scan(
			&out.ID, &out.NumeroSocio, &out.NombreCompleto, &out.Correo,
			&out.CuotaMensualBase, &out.Activo, &out.FechaRegistro,
		)
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("postgres: actualizar miembro: %w", err)
		}

		if !arg.Activo {
			if _, err := tx.ExecContext(ctx, `
				UPDATE refresh_tokens
				SET revoked = TRUE, revoked_at = NOW()
				WHERE id_usuario = $1 AND revoked = FALSE`, arg.UserID); err != nil {
				return fmt.Errorf("postgres: revocar refresh tokens al desactivar: %w", err)
			}
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO user_access_revocations (id_usuario, revoked_before)
				VALUES ($1, NOW())
				ON CONFLICT (id_usuario) DO UPDATE SET revoked_before = EXCLUDED.revoked_before`, arg.UserID); err != nil {
				return fmt.Errorf("postgres: revocar access tokens al desactivar: %w", err)
			}
		}

		if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(saldo_pendiente), 0.00) FROM cargos WHERE id_usuario = $1`, arg.UserID).Scan(&out.AdeudoTotal); err != nil {
			return fmt.Errorf("postgres: calcular adeudo miembro: %w", err)
		}
		return nil
	})
	return out, err
}

// --- Cargos ---

func (r *FinanceRepository) ListCharges(ctx context.Context, userID *int32) ([]domain.Charge, error) {
	baseQ := `
		SELECT
			c.id_cargo,
			c.id_usuario,
			COALESCE(u.numero_socio, ''),
			u.nombre_completo,
			c.tipo_cargo::text,
			c.concepto,
			COALESCE(c.categoria, CASE WHEN c.tipo_cargo = 'CUOTA_MENSUAL' THEN 'Cuota mensual' ELSE 'Otro' END),
			c.periodo_mes,
			c.periodo_anio,
			c.monto_total,
			c.monto_pagado,
			c.saldo_pendiente,
			c.estatus::text,
			TO_CHAR(c.fecha_emision, 'YYYY-MM-DD'),
			TO_CHAR(c.fecha_vencimiento, 'YYYY-MM-DD')
		FROM cargos c
		JOIN usuarios u ON u.id_usuario = c.id_usuario`

	var (
		rows *sql.Rows
		err  error
	)
	if userID != nil {
		rows, err = r.db.QueryContext(ctx, baseQ+` WHERE c.id_usuario = $1 ORDER BY c.fecha_emision DESC, c.id_cargo DESC`, *userID)
	} else {
		rows, err = r.db.QueryContext(ctx, baseQ+` ORDER BY c.fecha_emision DESC, c.id_cargo DESC`)
	}
	if err != nil {
		return nil, fmt.Errorf("postgres: listar cargos: %w", err)
	}
	defer rows.Close()

	out := make([]domain.Charge, 0)
	for rows.Next() {
		c, err := scanCharge(rows)
		if err != nil {
			return nil, fmt.Errorf("postgres: escanear cargo: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func scanCharge(row interface{ Scan(dest ...any) error }) (domain.Charge, error) {
	var (
		c          domain.Charge
		tipo       string
		estatus    string
		mes        sql.NullInt16
		anio       sql.NullInt16
		dueDateStr sql.NullString
	)
	err := row.Scan(
		&c.ID, &c.UserID, &c.MemberNumber, &c.MemberName,
		&tipo, &c.Concepto, &c.Categoria,
		&mes, &anio,
		&c.MontoTotal, &c.MontoPagado, &c.SaldoPendiente,
		&estatus, &c.FechaEmision, &dueDateStr,
	)
	if err != nil {
		return domain.Charge{}, err
	}
	c.TipoCargo = domain.ChargeType(tipo)
	c.Estatus = domain.ChargeStatus(estatus)
	c.Folio = domain.FormatChargeFolio(c.ID, c.TipoCargo)
	if mes.Valid {
		v := mes.Int16
		c.PeriodoMes = &v
	}
	if anio.Valid {
		v := anio.Int16
		c.PeriodoAnio = &v
	}
	if dueDateStr.Valid {
		v := dueDateStr.String
		c.FechaVencimiento = &v
	}
	return c, nil
}

func (r *FinanceRepository) PreviewMonthlyCharges(ctx context.Context, mes, anio int16) (domain.MonthlyPreview, error) {
	const q = `
		SELECT
			COUNT(*) FILTER (WHERE NOT has_charge AND cuota_mensual_base > 0)::int,
			COUNT(*) FILTER (WHERE has_charge)::int,
			COALESCE(SUM(cuota_mensual_base) FILTER (WHERE NOT has_charge AND cuota_mensual_base > 0), 0.00)
		FROM (
			SELECT
				u.cuota_mensual_base,
				EXISTS (
					SELECT 1 FROM cargos c
					WHERE c.id_usuario = u.id_usuario
					  AND c.tipo_cargo = 'CUOTA_MENSUAL'
					  AND c.periodo_mes = $1
					  AND c.periodo_anio = $2
				) AS has_charge
			FROM usuarios u
			WHERE u.rol = 'MIEMBRO' AND u.activo = TRUE
		) sub`
	out := domain.MonthlyPreview{Period: fmt.Sprintf("%04d-%02d", anio, mes)}
	err := r.db.QueryRowContext(ctx, q, mes, anio).Scan(&out.TargetsCount, &out.SkippedCount, &out.TotalAmount)
	return out, err
}

func (r *FinanceRepository) GenerateMonthlyCharges(ctx context.Context, arg ports.CreateMonthlyChargesParams) ([]domain.Charge, error) {
	out := make([]domain.Charge, 0)
	err := RunInTx(ctx, r.db, nil, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, lockKeyMonthly); err != nil {
			return fmt.Errorf("postgres: lock cuotas mensuales: %w", err)
		}
		const insQ = `
			WITH inserted AS (
				INSERT INTO cargos (
					id_usuario, tipo_cargo, concepto, categoria,
					periodo_mes, periodo_anio,
					monto_total, monto_pagado, saldo_pendiente,
					estatus, fecha_emision, fecha_vencimiento
				)
				SELECT
					u.id_usuario, 'CUOTA_MENSUAL', $1, 'Cuota mensual',
					$2, $3,
					u.cuota_mensual_base, 0.00, u.cuota_mensual_base,
					'PENDIENTE', $4::date, $5::date
				FROM usuarios u
				WHERE u.rol = 'MIEMBRO'
				  AND u.activo = TRUE
				  AND u.cuota_mensual_base > 0
				  AND NOT EXISTS (
					SELECT 1 FROM cargos c
					WHERE c.id_usuario = u.id_usuario
					  AND c.tipo_cargo = 'CUOTA_MENSUAL'
					  AND c.periodo_mes = $2
					  AND c.periodo_anio = $3
				  )
				ORDER BY u.id_usuario
				RETURNING *
			)
			SELECT
				i.id_cargo, i.id_usuario, COALESCE(u.numero_socio, ''), u.nombre_completo,
				i.tipo_cargo::text, i.concepto, COALESCE(i.categoria, 'Cuota mensual'),
				i.periodo_mes, i.periodo_anio,
				i.monto_total, i.monto_pagado, i.saldo_pendiente,
				i.estatus::text, TO_CHAR(i.fecha_emision, 'YYYY-MM-DD'), TO_CHAR(i.fecha_vencimiento, 'YYYY-MM-DD')
			FROM inserted i
			JOIN usuarios u ON u.id_usuario = i.id_usuario
			ORDER BY i.id_cargo`
		rows, err := tx.QueryContext(ctx, insQ, arg.Concepto, arg.PeriodoMes, arg.PeriodoAnio, arg.FechaEmision, arg.FechaVencimiento)
		if err != nil {
			return fmt.Errorf("postgres: generar cuotas mensuales: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			c, err := scanCharge(rows)
			if err != nil {
				return err
			}
			out = append(out, c)
		}
		return rows.Err()
	})
	return out, err
}

func (r *FinanceRepository) CreateExtraordinaryCharges(ctx context.Context, arg ports.CreateExtraordinaryChargeParams) ([]domain.Charge, error) {
	out := make([]domain.Charge, 0)
	err := RunInTx(ctx, r.db, nil, func(tx *sql.Tx) error {
		var (
			rows *sql.Rows
			err  error
		)
		if arg.TargetUserID != nil {
			const oneQ = `
				WITH inserted AS (
					INSERT INTO cargos (
						id_usuario, tipo_cargo, concepto, categoria,
						monto_total, monto_pagado, saldo_pendiente,
						estatus, fecha_emision, fecha_vencimiento
					)
					SELECT
						u.id_usuario, 'EXTRAORDINARIO', $1, $2,
						$3, 0.00, $3,
						'PENDIENTE', $4::date, $5::date
					FROM usuarios u
					WHERE u.id_usuario = $6 AND u.rol = 'MIEMBRO'
					RETURNING *
				)
				SELECT
					i.id_cargo, i.id_usuario, COALESCE(u.numero_socio, ''), u.nombre_completo,
					i.tipo_cargo::text, i.concepto, COALESCE(i.categoria, 'Otro'),
					i.periodo_mes, i.periodo_anio,
					i.monto_total, i.monto_pagado, i.saldo_pendiente,
					i.estatus::text, TO_CHAR(i.fecha_emision, 'YYYY-MM-DD'), TO_CHAR(i.fecha_vencimiento, 'YYYY-MM-DD')
				FROM inserted i
				JOIN usuarios u ON u.id_usuario = i.id_usuario`
			rows, err = tx.QueryContext(ctx, oneQ, arg.Concepto, arg.Categoria, arg.MontoTotal, arg.FechaEmision, arg.FechaVencimiento, *arg.TargetUserID)
		} else {
			const allQ = `
				WITH inserted AS (
					INSERT INTO cargos (
						id_usuario, tipo_cargo, concepto, categoria,
						monto_total, monto_pagado, saldo_pendiente,
						estatus, fecha_emision, fecha_vencimiento
					)
					SELECT
						u.id_usuario, 'EXTRAORDINARIO', $1, $2,
						$3, 0.00, $3,
						'PENDIENTE', $4::date, $5::date
					FROM usuarios u
					WHERE u.rol = 'MIEMBRO' AND u.activo = TRUE
					ORDER BY u.id_usuario
					RETURNING *
				)
				SELECT
					i.id_cargo, i.id_usuario, COALESCE(u.numero_socio, ''), u.nombre_completo,
					i.tipo_cargo::text, i.concepto, COALESCE(i.categoria, 'Otro'),
					i.periodo_mes, i.periodo_anio,
					i.monto_total, i.monto_pagado, i.saldo_pendiente,
					i.estatus::text, TO_CHAR(i.fecha_emision, 'YYYY-MM-DD'), TO_CHAR(i.fecha_vencimiento, 'YYYY-MM-DD')
				FROM inserted i
				JOIN usuarios u ON u.id_usuario = i.id_usuario
				ORDER BY i.id_cargo`
			rows, err = tx.QueryContext(ctx, allQ, arg.Concepto, arg.Categoria, arg.MontoTotal, arg.FechaEmision, arg.FechaVencimiento)
		}
		if err != nil {
			return fmt.Errorf("postgres: crear cargo extraordinario: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			c, err := scanCharge(rows)
			if err != nil {
				return err
			}
			out = append(out, c)
		}
		return rows.Err()
	})
	return out, err
}

// --- Pagos (ACID) ---

func (r *FinanceRepository) RegisterPaymentTx(ctx context.Context, arg ports.RegisterPaymentParams) (domain.Payment, error) {
	var payment domain.Payment
	err := RunInTx(ctx, r.db, nil, func(tx *sql.Tx) error {
		chargeIDs := make([]int32, len(arg.Detalles))
		for i, d := range arg.Detalles {
			chargeIDs[i] = d.ChargeID
		}
		sort.Slice(chargeIDs, func(i, j int) bool { return chargeIDs[i] < chargeIDs[j] })

		type lockedCharge struct {
			ID             int32
			UserID         int32
			Tipo           domain.ChargeType
			Concepto       string
			MontoTotal     decimal.Decimal
			MontoPagado    decimal.Decimal
			SaldoPendiente decimal.Decimal
		}
		locked := make(map[int32]lockedCharge, len(chargeIDs))

		const lockQ = `
			SELECT id_cargo, id_usuario, tipo_cargo::text, concepto, monto_total, monto_pagado, saldo_pendiente
			FROM cargos
			WHERE id_cargo = ANY($1)
			ORDER BY id_cargo
			FOR UPDATE`
		rows, err := tx.QueryContext(ctx, lockQ, chargeIDs)
		if err != nil {
			return fmt.Errorf("postgres: bloquear cargos: %w", err)
		}
		for rows.Next() {
			var (
				lc   lockedCharge
				tipo string
			)
			if err := rows.Scan(&lc.ID, &lc.UserID, &tipo, &lc.Concepto, &lc.MontoTotal, &lc.MontoPagado, &lc.SaldoPendiente); err != nil {
				rows.Close()
				return fmt.Errorf("postgres: leer cargo bloqueado: %w", err)
			}
			lc.Tipo = domain.ChargeType(tipo)
			locked[lc.ID] = lc
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()

		for _, d := range arg.Detalles {
			lc, ok := locked[d.ChargeID]
			if !ok {
				return domain.ErrNotFound
			}
			if lc.UserID != arg.UserID || !lc.SaldoPendiente.IsPositive() {
				return domain.ErrChargeNotPayable
			}
			if d.MontoAbonado.GreaterThan(lc.SaldoPendiente) {
				return domain.ErrExceedsBalance
			}
		}

		const insPayQ = `
			INSERT INTO pagos (id_usuario, registrado_por, monto_total_recibido, metodo_pago, referencia, fecha_pago)
			VALUES ($1, $2, $3, $4::metodo_pago_enum, $5, $6)
			RETURNING id_pago, fecha_pago`
		fechaPago := arg.FechaPago
		if fechaPago.IsZero() {
			fechaPago = time.Now()
		}
		if err := tx.QueryRowContext(ctx, insPayQ,
			arg.UserID, arg.RegisteredByID, arg.MontoTotalRecibido, string(arg.MetodoPago), arg.Referencia, fechaPago,
		).Scan(&payment.ID, &payment.FechaPago); err != nil {
			return fmt.Errorf("postgres: insertar pago: %w", err)
		}

		payment.Recibo = domain.FormatReceiptNumber(payment.ID)
		payment.UserID = arg.UserID
		payment.RegisteredByID = arg.RegisteredByID
		payment.MontoTotalRecibido = arg.MontoTotalRecibido
		payment.MetodoPago = arg.MetodoPago
		payment.Referencia = arg.Referencia
		payment.Detalles = make([]domain.PaymentDetail, 0, len(arg.Detalles))

		const insDetQ = `
			INSERT INTO detalle_pagos (id_pago, id_cargo, monto_abonado)
			VALUES ($1, $2, $3)
			RETURNING id_detalle`
		const updChargeQ = `
			UPDATE cargos
			SET
				monto_pagado = monto_pagado + $2,
				saldo_pendiente = monto_total - (monto_pagado + $2),
				estatus = CASE
					WHEN monto_pagado + $2 >= monto_total THEN 'LIQUIDADO'::estatus_cargo_enum
					ELSE 'PARCIAL'::estatus_cargo_enum
				END
			WHERE id_cargo = $1`

		for _, d := range arg.Detalles {
			var detID int32
			if err := tx.QueryRowContext(ctx, insDetQ, payment.ID, d.ChargeID, d.MontoAbonado).Scan(&detID); err != nil {
				return fmt.Errorf("postgres: insertar detalle_pago: %w", err)
			}
			if _, err := tx.ExecContext(ctx, updChargeQ, d.ChargeID, d.MontoAbonado); err != nil {
				return fmt.Errorf("postgres: actualizar saldo de cargo: %w", err)
			}
			lc := locked[d.ChargeID]
			payment.Detalles = append(payment.Detalles, domain.PaymentDetail{
				ID:           detID,
				PaymentID:    payment.ID,
				ChargeID:     d.ChargeID,
				ChargeFolio:  domain.FormatChargeFolio(lc.ID, lc.Tipo),
				ChargeTitle:  lc.Concepto,
				ChargeType:   lc.Tipo,
				MontoAbonado: d.MontoAbonado,
			})
		}

		const namesQ = `
			SELECT
				COALESCE(m.numero_socio, ''),
				m.nombre_completo,
				a.nombre_completo
			FROM usuarios m
			JOIN usuarios a ON a.id_usuario = $2
			WHERE m.id_usuario = $1`
		if err := tx.QueryRowContext(ctx, namesQ, arg.UserID, arg.RegisteredByID).Scan(
			&payment.MemberNumber, &payment.MemberName, &payment.RegisteredByName,
		); err != nil {
			return fmt.Errorf("postgres: leer nombres de pago: %w", err)
		}
		return nil
	})
	return payment, err
}

func (r *FinanceRepository) ListPayments(ctx context.Context, userID *int32) ([]domain.Payment, error) {
	baseQ := `
		SELECT
			p.id_pago,
			p.id_usuario,
			COALESCE(m.numero_socio, ''),
			m.nombre_completo,
			p.registrado_por,
			a.nombre_completo,
			p.fecha_pago,
			p.monto_total_recibido,
			p.metodo_pago::text,
			COALESCE(p.referencia, '')
		FROM pagos p
		JOIN usuarios m ON m.id_usuario = p.id_usuario
		JOIN usuarios a ON a.id_usuario = p.registrado_por`

	var (
		rows *sql.Rows
		err  error
	)
	if userID != nil {
		rows, err = r.db.QueryContext(ctx, baseQ+` WHERE p.id_usuario = $1 ORDER BY p.fecha_pago DESC, p.id_pago DESC`, *userID)
	} else {
		rows, err = r.db.QueryContext(ctx, baseQ+` ORDER BY p.fecha_pago DESC, p.id_pago DESC`)
	}
	if err != nil {
		return nil, fmt.Errorf("postgres: listar pagos: %w", err)
	}
	defer rows.Close()

	payments := make([]domain.Payment, 0)
	byID := make(map[int32]int)
	paymentIDs := make([]int32, 0)
	for rows.Next() {
		var (
			p      domain.Payment
			method string
		)
		if err := rows.Scan(
			&p.ID, &p.UserID, &p.MemberNumber, &p.MemberName,
			&p.RegisteredByID, &p.RegisteredByName, &p.FechaPago,
			&p.MontoTotalRecibido, &method, &p.Referencia,
		); err != nil {
			return nil, fmt.Errorf("postgres: escanear pago: %w", err)
		}
		p.Recibo = domain.FormatReceiptNumber(p.ID)
		p.MetodoPago = domain.PaymentMethod(method)
		p.Detalles = make([]domain.PaymentDetail, 0)
		byID[p.ID] = len(payments)
		paymentIDs = append(paymentIDs, p.ID)
		payments = append(payments, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(paymentIDs) == 0 {
		return payments, nil
	}

	const detQ = `
		SELECT
			dp.id_detalle,
			dp.id_pago,
			dp.id_cargo,
			c.tipo_cargo::text,
			c.concepto,
			dp.monto_abonado
		FROM detalle_pagos dp
		JOIN cargos c ON c.id_cargo = dp.id_cargo
		WHERE dp.id_pago = ANY($1)
		ORDER BY dp.id_detalle ASC`
	detRows, err := r.db.QueryContext(ctx, detQ, paymentIDs)
	if err != nil {
		return nil, fmt.Errorf("postgres: listar detalles de pago: %w", err)
	}
	defer detRows.Close()

	for detRows.Next() {
		var (
			d    domain.PaymentDetail
			tipo string
		)
		if err := detRows.Scan(&d.ID, &d.PaymentID, &d.ChargeID, &tipo, &d.ChargeTitle, &d.MontoAbonado); err != nil {
			return nil, fmt.Errorf("postgres: escanear detalle_pago: %w", err)
		}
		d.ChargeType = domain.ChargeType(tipo)
		d.ChargeFolio = domain.FormatChargeFolio(d.ChargeID, d.ChargeType)
		if idx, ok := byID[d.PaymentID]; ok {
			payments[idx].Detalles = append(payments[idx].Detalles, d)
		}
	}
	return payments, detRows.Err()
}

// --- Egresos (ACID) ---

func (r *FinanceRepository) ListExpenses(ctx context.Context) ([]domain.Expense, error) {
	const q = `
		SELECT
			e.id_egreso,
			e.registrado_por,
			u.nombre_completo,
			e.concepto,
			e.categoria,
			e.monto,
			e.fecha_egreso,
			COALESCE(e.comprobante_ref, ''),
			e.metodo_pago::text
		FROM egresos e
		JOIN usuarios u ON u.id_usuario = e.registrado_por
		ORDER BY e.fecha_egreso DESC, e.id_egreso DESC`
	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("postgres: listar egresos: %w", err)
	}
	defer rows.Close()

	out := make([]domain.Expense, 0)
	for rows.Next() {
		e, err := scanExpense(rows)
		if err != nil {
			return nil, fmt.Errorf("postgres: escanear egreso: %w", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func scanExpense(row interface{ Scan(dest ...any) error }) (domain.Expense, error) {
	var (
		e      domain.Expense
		method string
	)
	if err := row.Scan(
		&e.ID, &e.RegisteredByID, &e.RegisteredByName,
		&e.Concepto, &e.Categoria, &e.Monto,
		&e.FechaEgreso, &e.ComprobanteRef, &method,
	); err != nil {
		return domain.Expense{}, err
	}
	e.MetodoPago = domain.PaymentMethod(method)
	return e, nil
}

func (r *FinanceRepository) RegisterExpenseTx(ctx context.Context, arg ports.RegisterExpenseParams) (domain.Expense, error) {
	var exp domain.Expense
	err := RunInTx(ctx, r.db, nil, func(tx *sql.Tx) error {
		// Serializar egresos contra el saldo acumulado global para impedir sobregiros concurrentes.
		if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, lockKeyExpense); err != nil {
			return fmt.Errorf("postgres: lock egreso: %w", err)
		}

		var available decimal.Decimal
		const balQ = `SELECT saldo_acumulado_global FROM vw_saldo_acumulado_global`
		if err := tx.QueryRowContext(ctx, balQ).Scan(&available); err != nil {
			return fmt.Errorf("postgres: consultar saldo acumulado global: %w", err)
		}
		if arg.Monto.GreaterThan(available) {
			return domain.ErrInsufficientFunds
		}

		const insQ = `
			WITH inserted AS (
				INSERT INTO egresos (registrado_por, concepto, categoria, monto, fecha_egreso, comprobante_ref, metodo_pago)
				VALUES ($1, $2, $3, $4, $5, $6, $7::metodo_pago_enum)
				RETURNING id_egreso, registrado_por, concepto, categoria, monto, fecha_egreso, COALESCE(comprobante_ref, '') AS comprobante_ref, metodo_pago::text AS metodo_pago
			)
			SELECT
				i.id_egreso, i.registrado_por, u.nombre_completo,
				i.concepto, i.categoria, i.monto, i.fecha_egreso, i.comprobante_ref, i.metodo_pago
			FROM inserted i
			JOIN usuarios u ON u.id_usuario = i.registrado_por`
		var err error
		exp, err = scanExpense(tx.QueryRowContext(ctx, insQ,
			arg.RegisteredByID, arg.Concepto, arg.Categoria, arg.Monto, arg.FechaEgreso, arg.ComprobanteRef, string(arg.MetodoPago),
		))
		if err != nil {
			return fmt.Errorf("postgres: insertar egreso: %w", err)
		}
		return nil
	})
	return exp, err
}

// --- Dashboard y Cortes de Caja ---

func (r *FinanceRepository) GetGlobalBalance(ctx context.Context) (domain.GlobalBalance, error) {
	const q = `
		SELECT
			v.total_ingresos,
			v.total_egresos,
			v.saldo_acumulado_global,
			(SELECT COUNT(*) FROM pagos),
			(SELECT COUNT(*) FROM egresos),
			COALESCE((SELECT SUM(saldo_pendiente) FROM cargos WHERE saldo_pendiente > 0), 0.00),
			(SELECT COUNT(*) FROM cargos WHERE saldo_pendiente > 0)
		FROM vw_saldo_acumulado_global v`
	var out domain.GlobalBalance
	err := r.db.QueryRowContext(ctx, q).Scan(
		&out.TotalIngresos,
		&out.TotalEgresos,
		&out.SaldoAcumuladoGlobal,
		&out.PagosCount,
		&out.EgresosCount,
		&out.AdeudoPorCobrar,
		&out.CargosAbiertosCount,
	)
	return out, err
}

func (r *FinanceRepository) GetMonthlyFlow(ctx context.Context, months []string) ([]domain.MonthlyFlowPoint, error) {
	const q = `
		WITH periods AS (
			SELECT UNNEST($1::text[]) AS period
		),
		inc AS (
			SELECT TO_CHAR(fecha_pago, 'YYYY-MM') AS period, SUM(monto_total_recibido) AS total
			FROM pagos
			WHERE TO_CHAR(fecha_pago, 'YYYY-MM') = ANY($1::text[])
			GROUP BY 1
		),
		exp AS (
			SELECT TO_CHAR(fecha_egreso, 'YYYY-MM') AS period, SUM(monto) AS total
			FROM egresos
			WHERE TO_CHAR(fecha_egreso, 'YYYY-MM') = ANY($1::text[])
			GROUP BY 1
		)
		SELECT
			p.period,
			COALESCE(inc.total, 0.00),
			COALESCE(exp.total, 0.00)
		FROM periods p
		LEFT JOIN inc ON inc.period = p.period
		LEFT JOIN exp ON exp.period = p.period
		ORDER BY p.period ASC`
	rows, err := r.db.QueryContext(ctx, q, months)
	if err != nil {
		return nil, fmt.Errorf("postgres: flujo mensual: %w", err)
	}
	defer rows.Close()

	out := make([]domain.MonthlyFlowPoint, 0, len(months))
	for rows.Next() {
		var pt domain.MonthlyFlowPoint
		if err := rows.Scan(&pt.Period, &pt.Income, &pt.Expense); err != nil {
			return nil, err
		}
		out = append(out, pt)
	}
	return out, rows.Err()
}

func (r *FinanceRepository) GetMonthChargeStats(ctx context.Context, mes, anio int16) (domain.MonthChargeStats, error) {
	const q = `
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE estatus = 'LIQUIDADO'),
			COUNT(*) FILTER (WHERE estatus = 'PARCIAL'),
			COUNT(*) FILTER (WHERE estatus = 'PENDIENTE'),
			COALESCE(SUM(saldo_pendiente), 0.00)
		FROM cargos
		WHERE EXTRACT(MONTH FROM fecha_emision) = $1
		  AND EXTRACT(YEAR FROM fecha_emision) = $2`
	out := domain.MonthChargeStats{Period: fmt.Sprintf("%04d-%02d", anio, mes)}
	err := r.db.QueryRowContext(ctx, q, mes, anio).Scan(
		&out.TotalCount, &out.LiquidadoCount, &out.ParcialCount, &out.PendienteCount, &out.PorCobrar,
	)
	return out, err
}

func (r *FinanceRepository) ListRecentMovements(ctx context.Context, limit int) ([]domain.RecentMovement, error) {
	const q = `
		SELECT key, kind, fecha, concepto, detalle, metodo_pago, monto
		FROM (
			SELECT
				'p-' || p.id_pago AS key,
				'INGRESO' AS kind,
				p.fecha_pago AS fecha,
				COALESCE((
					SELECT STRING_AGG(c.concepto, ', ' ORDER BY dp.id_detalle)
					FROM detalle_pagos dp
					JOIN cargos c ON c.id_cargo = dp.id_cargo
					WHERE dp.id_pago = p.id_pago
				), 'Abono') AS concepto,
				COALESCE(u.numero_socio || ' · ', '') || u.nombre_completo AS detalle,
				p.metodo_pago::text AS metodo_pago,
				p.monto_total_recibido AS monto
			FROM pagos p
			JOIN usuarios u ON u.id_usuario = p.id_usuario
			UNION ALL
			SELECT
				'e-' || e.id_egreso AS key,
				'EGRESO' AS kind,
				e.fecha_egreso AS fecha,
				e.concepto AS concepto,
				e.categoria AS detalle,
				e.metodo_pago::text AS metodo_pago,
				e.monto AS monto
			FROM egresos e
		) movs
		ORDER BY fecha DESC
		LIMIT $1`
	rows, err := r.db.QueryContext(ctx, q, limit)
	if err != nil {
		return nil, fmt.Errorf("postgres: movimientos recientes: %w", err)
	}
	defer rows.Close()

	out := make([]domain.RecentMovement, 0, limit)
	for rows.Next() {
		var (
			m      domain.RecentMovement
			method string
		)
		if err := rows.Scan(&m.Key, &m.Kind, &m.Timestamp, &m.Concept, &m.Who, &method, &m.Monto); err != nil {
			return nil, err
		}
		m.MetodoPago = domain.PaymentMethod(method)
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *FinanceRepository) CalculateCashCut(ctx context.Context, startDate, endDate time.Time) (domain.CashCutCalculation, error) {
	startStr := startDate.Format("2006-01-02")
	endStr := endDate.Format("2006-01-02")

	calc := domain.CashCutCalculation{
		FechaInicio: startStr,
		FechaFin:    endStr,
	}

	const summaryQ = `
		SELECT saldo_inicial, ingresos_periodo, egresos_periodo, saldo_final
		FROM fn_calcular_corte_caja($1::date, $2::date)`
	if err := r.db.QueryRowContext(ctx, summaryQ, startStr, endStr).Scan(
		&calc.SaldoInicial,
		&calc.IngresosPeriodo,
		&calc.EgresosPeriodo,
		&calc.SaldoFinal,
	); err != nil {
		return domain.CashCutCalculation{}, fmt.Errorf("postgres: calcular corte de caja: %w", err)
	}
	calc.FlujoNeto = calc.IngresosPeriodo.Sub(calc.EgresosPeriodo)

	const incQ = `
		SELECT
			dp.id_detalle,
			p.id_pago,
			p.fecha_pago,
			p.id_usuario,
			COALESCE(u.numero_socio, ''),
			u.nombre_completo,
			c.id_cargo,
			c.concepto,
			c.tipo_cargo::text,
			p.metodo_pago::text,
			COALESCE(p.referencia, ''),
			dp.monto_abonado
		FROM detalle_pagos dp
		JOIN pagos p ON p.id_pago = dp.id_pago
		JOIN cargos c ON c.id_cargo = dp.id_cargo
		JOIN usuarios u ON u.id_usuario = p.id_usuario
		WHERE DATE(p.fecha_pago) BETWEEN $1::date AND $2::date
		ORDER BY p.fecha_pago ASC, dp.id_detalle ASC`
	incRows, err := r.db.QueryContext(ctx, incQ, startStr, endStr)
	if err != nil {
		return domain.CashCutCalculation{}, fmt.Errorf("postgres: ingresos del corte: %w", err)
	}
	defer incRows.Close()

	calc.Incomes = make([]domain.CashCutIncomeLine, 0)
	for incRows.Next() {
		var (
			ln     domain.CashCutIncomeLine
			tipo   string
			method string
		)
		if err := incRows.Scan(
			&ln.DetailID, &ln.PaymentID, &ln.FechaPago,
			&ln.MemberID, &ln.MemberNumber, &ln.MemberName,
			&ln.ChargeID, &ln.ChargeTitle, &tipo, &method, &ln.Referencia, &ln.Monto,
		); err != nil {
			return domain.CashCutCalculation{}, err
		}
		ln.Recibo = domain.FormatReceiptNumber(ln.PaymentID)
		ln.ChargeType = domain.ChargeType(tipo)
		ln.MetodoPago = domain.PaymentMethod(method)
		calc.Incomes = append(calc.Incomes, ln)
	}
	if err := incRows.Err(); err != nil {
		return domain.CashCutCalculation{}, err
	}

	const expQ = `
		SELECT
			e.id_egreso,
			e.registrado_por,
			u.nombre_completo,
			e.concepto,
			e.categoria,
			e.monto,
			e.fecha_egreso,
			COALESCE(e.comprobante_ref, ''),
			e.metodo_pago::text
		FROM egresos e
		JOIN usuarios u ON u.id_usuario = e.registrado_por
		WHERE DATE(e.fecha_egreso) BETWEEN $1::date AND $2::date
		ORDER BY e.fecha_egreso ASC, e.id_egreso ASC`
	expRows, err := r.db.QueryContext(ctx, expQ, startStr, endStr)
	if err != nil {
		return domain.CashCutCalculation{}, fmt.Errorf("postgres: egresos del corte: %w", err)
	}
	defer expRows.Close()

	calc.Expenses = make([]domain.Expense, 0)
	for expRows.Next() {
		e, err := scanExpense(expRows)
		if err != nil {
			return domain.CashCutCalculation{}, err
		}
		calc.Expenses = append(calc.Expenses, e)
	}
	if err := expRows.Err(); err != nil {
		return domain.CashCutCalculation{}, err
	}

	calc.ByMethod = groupIncomes(calc.Incomes, func(i domain.CashCutIncomeLine) (string, string) {
		lbl := formatMethodLabel(i.MetodoPago)
		return string(i.MetodoPago), lbl
	})
	calc.ByType = groupIncomes(calc.Incomes, func(i domain.CashCutIncomeLine) (string, string) {
		if i.ChargeType == domain.ChargeTypeMonthly {
			return string(i.ChargeType), "Cuotas ordinarias"
		}
		return string(i.ChargeType), "Cargos extraordinarios"
	})
	calc.ByMember = groupIncomes(calc.Incomes, func(i domain.CashCutIncomeLine) (string, string) {
		return fmt.Sprintf("%d", i.MemberID), strings.TrimSpace(i.MemberNumber + " · " + i.MemberName)
	})
	calc.ByConcept = groupIncomes(calc.Incomes, func(i domain.CashCutIncomeLine) (string, string) {
		return i.ChargeTitle, i.ChargeTitle
	})
	calc.ByCategory = groupExpenses(calc.Expenses)

	return calc, nil
}

func (r *FinanceRepository) SaveCashCutTx(ctx context.Context, arg ports.SaveCashCutParams) (domain.CashCutRecord, error) {
	var rec domain.CashCutRecord
	startStr := arg.FechaInicio.Format("2006-01-02")
	endStr := arg.FechaFin.Format("2006-01-02")

	err := RunInTx(ctx, r.db, nil, func(tx *sql.Tx) error {
		var sIni, sIn, sOut, sFin decimal.Decimal
		if err := tx.QueryRowContext(ctx, `SELECT saldo_inicial, ingresos_periodo, egresos_periodo, saldo_final FROM fn_calcular_corte_caja($1::date, $2::date)`, startStr, endStr).Scan(
			&sIni, &sIn, &sOut, &sFin,
		); err != nil {
			return fmt.Errorf("postgres: calcular corte para guardar: %w", err)
		}

		endTS := time.Date(arg.FechaFin.Year(), arg.FechaFin.Month(), arg.FechaFin.Day(), 23, 59, 59, 0, time.UTC)
		fechaCierre := arg.FechaCierre
		if fechaCierre.IsZero() {
			fechaCierre = time.Now()
		}
		const insQ = `
			WITH inserted AS (
				INSERT INTO cortes_caja (
					registrado_por, fecha_inicio, fecha_fin,
					saldo_inicial, ingresos_periodo, egresos_periodo, saldo_final, observaciones, fecha_cierre
				)
				VALUES ($1, $2::timestamp, $3::timestamp, $4, $5, $6, $7, NULLIF($8, ''), $9)
				RETURNING id_corte, registrado_por, fecha_inicio, fecha_fin, saldo_inicial, ingresos_periodo, egresos_periodo, saldo_final, fecha_cierre, COALESCE(observaciones, '') AS observaciones
			)
			SELECT
				i.id_corte, i.registrado_por, u.nombre_completo,
				i.fecha_inicio, i.fecha_fin, i.saldo_inicial, i.ingresos_periodo, i.egresos_periodo, i.saldo_final, i.fecha_cierre, i.observaciones
			FROM inserted i
			JOIN usuarios u ON u.id_usuario = i.registrado_por`
		return tx.QueryRowContext(ctx, insQ,
			arg.RegisteredByID, arg.FechaInicio, endTS, sIni, sIn, sOut, sFin, arg.Observaciones, fechaCierre,
		).Scan(
			&rec.ID, &rec.RegisteredByID, &rec.RegisteredByName,
			&rec.FechaInicio, &rec.FechaFin, &rec.SaldoInicial,
			&rec.IngresosPeriodo, &rec.EgresosPeriodo, &rec.SaldoFinal,
			&rec.FechaCierre, &rec.Observaciones,
		)
	})
	return rec, err
}

func (r *FinanceRepository) ListCashCuts(ctx context.Context) ([]domain.CashCutRecord, error) {
	const q = `
		SELECT
			c.id_corte, c.registrado_por, u.nombre_completo,
			c.fecha_inicio, c.fecha_fin, c.saldo_inicial,
			c.ingresos_periodo, c.egresos_periodo, c.saldo_final,
			c.fecha_cierre, COALESCE(c.observaciones, '')
		FROM cortes_caja c
		JOIN usuarios u ON u.id_usuario = c.registrado_por
		ORDER BY c.fecha_cierre DESC, c.id_corte DESC`
	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("postgres: listar cortes de caja: %w", err)
	}
	defer rows.Close()

	out := make([]domain.CashCutRecord, 0)
	for rows.Next() {
		var rec domain.CashCutRecord
		if err := rows.Scan(
			&rec.ID, &rec.RegisteredByID, &rec.RegisteredByName,
			&rec.FechaInicio, &rec.FechaFin, &rec.SaldoInicial,
			&rec.IngresosPeriodo, &rec.EgresosPeriodo, &rec.SaldoFinal,
			&rec.FechaCierre, &rec.Observaciones,
		); err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

func groupIncomes(lines []domain.CashCutIncomeLine, keyLabel func(domain.CashCutIncomeLine) (string, string)) []domain.CashCutGroup {
	m := make(map[string]domain.CashCutGroup)
	for _, l := range lines {
		k, lbl := keyLabel(l)
		g := m[k]
		if g.Key == "" {
			g = domain.CashCutGroup{Key: k, Label: lbl, Amount: decimal.Zero}
		}
		g.Count++
		g.Amount = g.Amount.Add(l.Monto)
		m[k] = g
	}
	return sortGroups(m)
}

func groupExpenses(items []domain.Expense) []domain.CashCutGroup {
	m := make(map[string]domain.CashCutGroup)
	for _, e := range items {
		g := m[e.Categoria]
		if g.Key == "" {
			g = domain.CashCutGroup{Key: e.Categoria, Label: e.Categoria, Amount: decimal.Zero}
		}
		g.Count++
		g.Amount = g.Amount.Add(e.Monto)
		m[e.Categoria] = g
	}
	return sortGroups(m)
}

func sortGroups(m map[string]domain.CashCutGroup) []domain.CashCutGroup {
	out := make([]domain.CashCutGroup, 0, len(m))
	for _, g := range m {
		out = append(out, g)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].Amount.Equal(out[j].Amount) {
			return out[i].Amount.GreaterThan(out[j].Amount)
		}
		return out[i].Label < out[j].Label
	})
	return out
}

func formatMethodLabel(m domain.PaymentMethod) string {
	switch m {
	case domain.PaymentMethodCash:
		return "Efectivo"
	case domain.PaymentMethodTransfer:
		return "Transferencia"
	case domain.PaymentMethodCard:
		return "Tarjeta"
	default:
		return string(m)
	}
}
