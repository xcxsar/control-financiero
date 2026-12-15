-- Limpieza de datos de diciembre 2026 y seed histórico julio–noviembre 2026.
-- Idempotente: elimina los datos del rango/periodos que este seed gestiona y los reinserta.
-- Ejecutar después de 001_usuarios.sql (requiere que existan los usuarios del seed).

DO $$
DECLARE
    v_admin_id INTEGER;
    v_month SMALLINT;
    v_year SMALLINT := 2026;
    v_user RECORD;
    v_charge_id INTEGER;
    v_payment_id INTEGER;
    v_monto DECIMAL(10,2);
    v_abono DECIMAL(10,2);
    v_fecha_pago TIMESTAMP;
    v_fecha_cargo DATE;
    v_vencimiento DATE;
    v_concepto VARCHAR(150);
    v_cat VARCHAR(60);
    v_metodo metodo_pago_enum;
    v_ref VARCHAR(80);
    v_egreso_fecha TIMESTAMP;
    v_egreso_monto DECIMAL(10,2);
BEGIN
    SELECT id_usuario INTO v_admin_id
    FROM usuarios
    WHERE correo = 'cesar.beltran@controlfinanciero.local';

    IF v_admin_id IS NULL THEN
        RAISE EXCEPTION 'No se encontró el usuario admin del seed (cesar.beltran@controlfinanciero.local)';
    END IF;

    ---------------------------------------------------------------------------
    -- 1) LIMPIEZA: datos de diciembre 2026 creados previamente
    --    (cargos del periodo 12/2026, pagos/egresos/cortes de diciembre 2026)
    ---------------------------------------------------------------------------
    -- Detalles de pagos que aplican a cargos de diciembre 2026 (por periodo o por fecha de emisión)
    DELETE FROM detalle_pagos dp
    USING cargos c
    WHERE dp.id_cargo = c.id_cargo
      AND (
        (c.periodo_anio = 2026 AND c.periodo_mes = 12)
        OR (c.fecha_emision >= DATE '2026-12-01' AND c.fecha_emision < DATE '2027-01-01')
      );

    -- Cargos de diciembre 2026 (ordinarios del periodo y extraordinarios emitidos en diciembre)
    DELETE FROM cargos
    WHERE (periodo_anio = 2026 AND periodo_mes = 12)
       OR (fecha_emision >= DATE '2026-12-01' AND fecha_emision < DATE '2027-01-01');

    -- Pagos de diciembre 2026 que ya no tengan detalles (quedan huérfanos tras la limpieza)
    DELETE FROM pagos p
    WHERE DATE(p.fecha_pago) >= DATE '2026-12-01'
      AND DATE(p.fecha_pago) < DATE '2027-01-01'
      AND NOT EXISTS (SELECT 1 FROM detalle_pagos dp WHERE dp.id_pago = p.id_pago);

    -- Re-sincroniza montos de pagos que perdieron algún detalle (p. ej. pago mixto)
    UPDATE pagos p
    SET monto_total_recibido = sub.total
    FROM (
        SELECT id_pago, SUM(monto_abonado) AS total
        FROM detalle_pagos
        GROUP BY id_pago
    ) sub
    WHERE p.id_pago = sub.id_pago
      AND p.monto_total_recibido <> sub.total;

    -- Elimina recibos que quedaron sin detalles tras la limpieza
    DELETE FROM pagos p
    WHERE NOT EXISTS (SELECT 1 FROM detalle_pagos dp WHERE dp.id_pago = p.id_pago)
      AND DATE(p.fecha_pago) >= DATE '2026-12-01'
      AND DATE(p.fecha_pago) < DATE '2027-01-01';

    -- Egresos de diciembre 2026
    DELETE FROM egresos
    WHERE DATE(fecha_egreso) >= DATE '2026-12-01'
      AND DATE(fecha_egreso) < DATE '2027-01-01';

    -- Cortes de caja que toquen diciembre 2026
    DELETE FROM cortes_caja
    WHERE DATE(fecha_inicio) >= DATE '2026-12-01'
       OR DATE(fecha_fin) >= DATE '2026-12-01';

    ---------------------------------------------------------------------------
    -- 2) LIMPIEZA del rango histórico que este seed va a recrear (jul-nov 2026)
    --    para que sea idempotente.
    ---------------------------------------------------------------------------
    DELETE FROM detalle_pagos dp
    USING cargos c
    WHERE dp.id_cargo = c.id_cargo
      AND (
        (c.periodo_anio = 2026 AND c.periodo_mes BETWEEN 7 AND 11)
        OR (c.tipo_cargo = 'EXTRAORDINARIO'
            AND c.concepto IN ('Certificación anual 2026', 'Cuota extraordinaria de mantenimiento')
            AND c.fecha_emision >= DATE '2026-07-01' AND c.fecha_emision < DATE '2026-12-01')
      );

    DELETE FROM cargos
    WHERE (periodo_anio = 2026 AND periodo_mes BETWEEN 7 AND 11)
       OR (tipo_cargo = 'EXTRAORDINARIO'
           AND concepto IN ('Certificación anual 2026', 'Cuota extraordinaria de mantenimiento')
           AND fecha_emision >= DATE '2026-07-01' AND fecha_emision < DATE '2026-12-01');

    DELETE FROM pagos p
    WHERE DATE(p.fecha_pago) >= DATE '2026-07-01'
      AND DATE(p.fecha_pago) < DATE '2026-12-01'
      AND NOT EXISTS (SELECT 1 FROM detalle_pagos dp WHERE dp.id_pago = p.id_pago);

    -- Re-sincroniza montos de pagos del rango que perdieron algún detalle
    UPDATE pagos p
    SET monto_total_recibido = sub.total
    FROM (
        SELECT id_pago, SUM(monto_abonado) AS total
        FROM detalle_pagos
        GROUP BY id_pago
    ) sub
    WHERE p.id_pago = sub.id_pago
      AND DATE(p.fecha_pago) >= DATE '2026-07-01'
      AND DATE(p.fecha_pago) < DATE '2026-12-01'
      AND p.monto_total_recibido <> sub.total;

    DELETE FROM egresos
    WHERE DATE(fecha_egreso) >= DATE '2026-07-01'
      AND DATE(fecha_egreso) < DATE '2026-12-01'
      AND comprobante_ref LIKE 'SEED-HIST-%';

    DELETE FROM cortes_caja
    WHERE observaciones = 'Corte histórico seed jul-nov 2026';

    ---------------------------------------------------------------------------
    -- 3) CARGOS MENSUALES (julio-noviembre 2026) para miembros activos
    ---------------------------------------------------------------------------
    FOR v_month IN 7..11 LOOP
        v_fecha_cargo := make_date(v_year, v_month, 1);
        v_vencimiento := make_date(v_year, v_month, 10);
        v_concepto := CASE v_month
            WHEN 7 THEN 'Cuota ordinaria jul 2026'
            WHEN 8 THEN 'Cuota ordinaria ago 2026'
            WHEN 9 THEN 'Cuota ordinaria sep 2026'
            WHEN 10 THEN 'Cuota ordinaria oct 2026'
            WHEN 11 THEN 'Cuota ordinaria nov 2026'
        END;

        FOR v_user IN
            SELECT id_usuario, numero_socio, cuota_mensual_base
            FROM usuarios
            WHERE rol = 'MIEMBRO' AND activo = TRUE AND cuota_mensual_base > 0
            ORDER BY id_usuario
        LOOP
            INSERT INTO cargos (
                id_usuario, tipo_cargo, concepto, categoria,
                periodo_mes, periodo_anio,
                monto_total, monto_pagado, saldo_pendiente,
                estatus, fecha_emision, fecha_vencimiento
            ) VALUES (
                v_user.id_usuario, 'CUOTA_MENSUAL', v_concepto, 'Cuota mensual',
                v_month, v_year,
                v_user.cuota_mensual_base, 0.00, v_user.cuota_mensual_base,
                'PENDIENTE', v_fecha_cargo, v_vencimiento
            )
            RETURNING id_cargo, monto_total INTO v_charge_id, v_monto;

            -- Patrón de pagos histórico (determinista por socio/mes):
            -- 0001,0002,0003: pagan completo cada mes (puntuales)
            -- 0004: paga completo jul-sep, parcial oct (300), completo nov
            -- 0005: paga completo jul-oct, pendiente nov
            -- 0006: paga completo todos los meses
            -- 0007: no existe en activos? (0007 está activo en seed actual) -> paga jul-ago, parcial sep, nada oct-nov
            -- 0008: paga completo jul-sep, completo oct, parcial nov
            v_abono := 0.00;
            v_metodo := CASE WHEN v_month IN (7,9,11) THEN 'TRANSFERENCIA'::metodo_pago_enum
                             WHEN v_month = 8 THEN 'EFECTIVO'::metodo_pago_enum
                             ELSE 'TARJETA'::metodo_pago_enum END;
            v_ref := CASE v_metodo
                        WHEN 'EFECTIVO' THEN 'Caja 01'
                        WHEN 'TRANSFERENCIA' THEN 'SPEI ' || (7000000 + v_user.id_usuario * 100 + v_month)::text
                        ELSE 'Aut. ' || (100000 + v_user.id_usuario * 100 + v_month)::text
                     END;

            IF v_user.numero_socio IN ('0001','0002','0003','0006') THEN
                v_abono := v_monto;
                v_fecha_pago := make_date(v_year, v_month, 5) + time '10:30:00';
            ELSIF v_user.numero_socio = '0004' THEN
                IF v_month IN (7,8,9,11) THEN
                    v_abono := v_monto;
                    v_fecha_pago := make_date(v_year, v_month, 6) + time '12:15:00';
                ELSIF v_month = 10 THEN
                    v_abono := 300.00; -- parcial
                    v_fecha_pago := make_date(v_year, v_month, 8) + time '09:45:00';
                    v_metodo := 'TRANSFERENCIA';
                    v_ref := 'SPEI 740010';
                END IF;
            ELSIF v_user.numero_socio = '0005' THEN
                IF v_month IN (7,8,9,10) THEN
                    v_abono := v_monto;
                    v_fecha_pago := make_date(v_year, v_month, 7) + time '11:00:00';
                ELSE
                    v_abono := 0.00; -- nov pendiente
                END IF;
            ELSIF v_user.numero_socio = '0007' THEN
                IF v_month IN (7,8) THEN
                    v_abono := v_monto;
                    v_fecha_pago := make_date(v_year, v_month, 4) + time '13:20:00';
                ELSIF v_month = 9 THEN
                    v_abono := 300.00; -- parcial
                    v_fecha_pago := make_date(v_year, v_month, 15) + time '16:10:00';
                    v_metodo := 'EFECTIVO';
                    v_ref := 'Caja 01';
                ELSE
                    v_abono := 0.00; -- oct-nov pendiente
                END IF;
            ELSIF v_user.numero_socio = '0008' THEN
                IF v_month IN (7,8,9,10) THEN
                    v_abono := v_monto;
                    v_fecha_pago := make_date(v_year, v_month, 9) + time '18:05:00';
                ELSIF v_month = 11 THEN
                    v_abono := 250.00; -- parcial
                    v_fecha_pago := make_date(v_year, v_month, 12) + time '10:00:00';
                    v_metodo := 'TRANSFERENCIA';
                    v_ref := 'SPEI 780011';
                END IF;
            ELSE
                -- default: paga completo
                v_abono := v_monto;
                v_fecha_pago := make_date(v_year, v_month, 5) + time '10:00:00';
            END IF;

            IF v_abono > 0 THEN
                INSERT INTO pagos (id_usuario, registrado_por, fecha_pago, monto_total_recibido, metodo_pago, referencia)
                VALUES (v_user.id_usuario, v_admin_id, v_fecha_pago, v_abono, v_metodo, v_ref)
                RETURNING id_pago INTO v_payment_id;

                INSERT INTO detalle_pagos (id_pago, id_cargo, monto_abonado)
                VALUES (v_payment_id, v_charge_id, v_abono);

                UPDATE cargos
                SET monto_pagado = v_abono,
                    saldo_pendiente = monto_total - v_abono,
                    estatus = CASE WHEN v_abono >= monto_total THEN 'LIQUIDADO'::estatus_cargo_enum
                                   ELSE 'PARCIAL'::estatus_cargo_enum END
                WHERE id_cargo = v_charge_id;
            END IF;
        END LOOP;
    END LOOP;

    ---------------------------------------------------------------------------
    -- 4) CARGOS EXTRAORDINARIOS históricos (jul-nov 2026)
    ---------------------------------------------------------------------------
    -- Certificación anual 2026 (emitida en julio) para todos los miembros activos
    FOR v_user IN
        SELECT id_usuario, numero_socio FROM usuarios
        WHERE rol = 'MIEMBRO' AND activo = TRUE
        ORDER BY id_usuario
    LOOP
        INSERT INTO cargos (
            id_usuario, tipo_cargo, concepto, categoria,
            periodo_mes, periodo_anio,
            monto_total, monto_pagado, saldo_pendiente,
            estatus, fecha_emision, fecha_vencimiento
        ) VALUES (
            v_user.id_usuario, 'EXTRAORDINARIO', 'Certificación anual 2026', 'Certificación',
            NULL, NULL,
            1200.00, 0.00, 1200.00,
            'PENDIENTE', DATE '2026-07-15', DATE '2026-08-15'
        ) RETURNING id_cargo INTO v_charge_id;

        -- La mayoría la liquidó en agosto; 0005 parcial; 0007 pendiente
        IF v_user.numero_socio IN ('0001','0002','0003','0004','0006','0008') THEN
            INSERT INTO pagos (id_usuario, registrado_por, fecha_pago, monto_total_recibido, metodo_pago, referencia)
            VALUES (v_user.id_usuario, v_admin_id, TIMESTAMP '2026-08-10 10:00:00', 1200.00, 'TRANSFERENCIA', 'SPEI CERT-' || v_user.numero_socio)
            RETURNING id_pago INTO v_payment_id;
            INSERT INTO detalle_pagos (id_pago, id_cargo, monto_abonado) VALUES (v_payment_id, v_charge_id, 1200.00);
            UPDATE cargos SET monto_pagado = 1200.00, saldo_pendiente = 0.00, estatus = 'LIQUIDADO' WHERE id_cargo = v_charge_id;
        ELSIF v_user.numero_socio = '0005' THEN
            INSERT INTO pagos (id_usuario, registrado_por, fecha_pago, monto_total_recibido, metodo_pago, referencia)
            VALUES (v_user.id_usuario, v_admin_id, TIMESTAMP '2026-08-20 09:30:00', 600.00, 'EFECTIVO', 'Caja 01')
            RETURNING id_pago INTO v_payment_id;
            INSERT INTO detalle_pagos (id_pago, id_cargo, monto_abonado) VALUES (v_payment_id, v_charge_id, 600.00);
            UPDATE cargos SET monto_pagado = 600.00, saldo_pendiente = 600.00, estatus = 'PARCIAL' WHERE id_cargo = v_charge_id;
        END IF;
        -- 0007 queda pendiente
    END LOOP;

    -- Cuota extraordinaria de mantenimiento (septiembre) para todos los miembros activos
    FOR v_user IN
        SELECT id_usuario, numero_socio FROM usuarios
        WHERE rol = 'MIEMBRO' AND activo = TRUE
        ORDER BY id_usuario
    LOOP
        INSERT INTO cargos (
            id_usuario, tipo_cargo, concepto, categoria,
            periodo_mes, periodo_anio,
            monto_total, monto_pagado, saldo_pendiente,
            estatus, fecha_emision, fecha_vencimiento
        ) VALUES (
            v_user.id_usuario, 'EXTRAORDINARIO', 'Cuota extraordinaria de mantenimiento', 'Mantenimiento',
            NULL, NULL,
            800.00, 0.00, 800.00,
            'PENDIENTE', DATE '2026-09-05', DATE '2026-09-30'
        ) RETURNING id_cargo INTO v_charge_id;

        IF v_user.numero_socio IN ('0001','0002','0003','0004','0006') THEN
            INSERT INTO pagos (id_usuario, registrado_por, fecha_pago, monto_total_recibido, metodo_pago, referencia)
            VALUES (v_user.id_usuario, v_admin_id, TIMESTAMP '2026-09-18 11:00:00', 800.00, 'TRANSFERENCIA', 'SPEI MANT-' || v_user.numero_socio)
            RETURNING id_pago INTO v_payment_id;
            INSERT INTO detalle_pagos (id_pago, id_cargo, monto_abonado) VALUES (v_payment_id, v_charge_id, 800.00);
            UPDATE cargos SET monto_pagado = 800.00, saldo_pendiente = 0.00, estatus = 'LIQUIDADO' WHERE id_cargo = v_charge_id;
        ELSIF v_user.numero_socio = '0008' THEN
            INSERT INTO pagos (id_usuario, registrado_por, fecha_pago, monto_total_recibido, metodo_pago, referencia)
            VALUES (v_user.id_usuario, v_admin_id, TIMESTAMP '2026-09-25 14:30:00', 400.00, 'TARJETA', 'Aut. 880008')
            RETURNING id_pago INTO v_payment_id;
            INSERT INTO detalle_pagos (id_pago, id_cargo, monto_abonado) VALUES (v_payment_id, v_charge_id, 400.00);
            UPDATE cargos SET monto_pagado = 400.00, saldo_pendiente = 400.00, estatus = 'PARCIAL' WHERE id_cargo = v_charge_id;
        END IF;
        -- 0005, 0007 pendientes
    END LOOP;

    ---------------------------------------------------------------------------
    -- 5) EGRESOS históricos (jul-nov 2026)
    ---------------------------------------------------------------------------
    INSERT INTO egresos (registrado_por, concepto, categoria, monto, fecha_egreso, comprobante_ref, metodo_pago) VALUES
        (v_admin_id, 'Pago de energía eléctrica (CFE)', 'Servicios',            1850.00, TIMESTAMP '2026-07-10 12:00:00', 'SEED-HIST-CFE-202607', 'TRANSFERENCIA'),
        (v_admin_id, 'Servicio de internet y telefonía', 'Servicios',           690.00,  TIMESTAMP '2026-07-12 09:00:00', 'SEED-HIST-INT-202607', 'TRANSFERENCIA'),
        (v_admin_id, 'Papelería y consumibles de oficina','Papelería',          420.00,  TIMESTAMP '2026-07-18 10:30:00', 'SEED-HIST-PAP-202607', 'EFECTIVO'),
        (v_admin_id, 'Honorarios contables julio',        'Honorarios y nómina', 3500.00, TIMESTAMP '2026-07-25 11:00:00', 'SEED-HIST-HON-202607', 'TRANSFERENCIA'),

        (v_admin_id, 'Pago de energía eléctrica (CFE)', 'Servicios',            1920.00, TIMESTAMP '2026-08-10 12:00:00', 'SEED-HIST-CFE-202608', 'TRANSFERENCIA'),
        (v_admin_id, 'Servicio de internet y telefonía', 'Servicios',           690.00,  TIMESTAMP '2026-08-12 09:00:00', 'SEED-HIST-INT-202608', 'TRANSFERENCIA'),
        (v_admin_id, 'Mantenimiento de jardinería',      'Mantenimiento',       1500.00, TIMESTAMP '2026-08-20 08:00:00', 'SEED-HIST-MAN-202608', 'EFECTIVO'),
        (v_admin_id, 'Honorarios contables agosto',      'Honorarios y nómina', 3500.00, TIMESTAMP '2026-08-25 11:00:00', 'SEED-HIST-HON-202608', 'TRANSFERENCIA'),

        (v_admin_id, 'Pago de energía eléctrica (CFE)', 'Servicios',            2010.00, TIMESTAMP '2026-09-10 12:00:00', 'SEED-HIST-CFE-202609', 'TRANSFERENCIA'),
        (v_admin_id, 'Servicio de internet y telefonía', 'Servicios',           690.00,  TIMESTAMP '2026-09-12 09:00:00', 'SEED-HIST-INT-202609', 'TRANSFERENCIA'),
        (v_admin_id, 'Reparación de luminarias',         'Mantenimiento',       980.00,  TIMESTAMP '2026-09-22 13:00:00', 'SEED-HIST-MAN-202609', 'EFECTIVO'),
        (v_admin_id, 'Honorarios contables septiembre',  'Honorarios y nómina', 3500.00, TIMESTAMP '2026-09-25 11:00:00', 'SEED-HIST-HON-202609', 'TRANSFERENCIA'),

        (v_admin_id, 'Pago de energía eléctrica (CFE)', 'Servicios',            1780.00, TIMESTAMP '2026-10-10 12:00:00', 'SEED-HIST-CFE-202610', 'TRANSFERENCIA'),
        (v_admin_id, 'Servicio de internet y telefonía', 'Servicios',           690.00,  TIMESTAMP '2026-10-12 09:00:00', 'SEED-HIST-INT-202610', 'TRANSFERENCIA'),
        (v_admin_id, 'Compra de material de limpieza',   'Insumos',             560.00,  TIMESTAMP '2026-10-16 10:00:00', 'SEED-HIST-INS-202610', 'EFECTIVO'),
        (v_admin_id, 'Honorarios contables octubre',     'Honorarios y nómina', 3500.00, TIMESTAMP '2026-10-25 11:00:00', 'SEED-HIST-HON-202610', 'TRANSFERENCIA'),

        (v_admin_id, 'Pago de energía eléctrica (CFE)', 'Servicios',            1895.00, TIMESTAMP '2026-11-10 12:00:00', 'SEED-HIST-CFE-202611', 'TRANSFERENCIA'),
        (v_admin_id, 'Servicio de internet y telefonía', 'Servicios',           690.00,  TIMESTAMP '2026-11-12 09:00:00', 'SEED-HIST-INT-202611', 'TRANSFERENCIA'),
        (v_admin_id, 'Impermeabilización (anticipo)',    'Mantenimiento',       4500.00, TIMESTAMP '2026-11-20 09:00:00', 'SEED-HIST-MAN-202611', 'TRANSFERENCIA'),
        (v_admin_id, 'Honorarios contables noviembre',   'Honorarios y nómina', 3500.00, TIMESTAMP '2026-11-25 11:00:00', 'SEED-HIST-HON-202611', 'TRANSFERENCIA');

    ---------------------------------------------------------------------------
    -- 6) Corte de caja histórico (julio-noviembre 2026)
    ---------------------------------------------------------------------------
    INSERT INTO cortes_caja (
        registrado_por, fecha_inicio, fecha_fin,
        saldo_inicial, ingresos_periodo, egresos_periodo, saldo_final,
        fecha_cierre, observaciones
    )
    SELECT
        v_admin_id,
        TIMESTAMP '2026-07-01 00:00:00',
        TIMESTAMP '2026-11-30 23:59:59',
        COALESCE((SELECT SUM(monto_total_recibido) FROM pagos WHERE DATE(fecha_pago) < DATE '2026-07-01'), 0.00)
            - COALESCE((SELECT SUM(monto) FROM egresos WHERE DATE(fecha_egreso) < DATE '2026-07-01'), 0.00),
        COALESCE((SELECT SUM(monto_total_recibido) FROM pagos WHERE DATE(fecha_pago) BETWEEN DATE '2026-07-01' AND DATE '2026-11-30'), 0.00),
        COALESCE((SELECT SUM(monto) FROM egresos WHERE DATE(fecha_egreso) BETWEEN DATE '2026-07-01' AND DATE '2026-11-30'), 0.00),
        (COALESCE((SELECT SUM(monto_total_recibido) FROM pagos WHERE DATE(fecha_pago) < DATE '2026-07-01'), 0.00)
            - COALESCE((SELECT SUM(monto) FROM egresos WHERE DATE(fecha_egreso) < DATE '2026-07-01'), 0.00))
        + COALESCE((SELECT SUM(monto_total_recibido) FROM pagos WHERE DATE(fecha_pago) BETWEEN DATE '2026-07-01' AND DATE '2026-11-30'), 0.00)
        - COALESCE((SELECT SUM(monto) FROM egresos WHERE DATE(fecha_egreso) BETWEEN DATE '2026-07-01' AND DATE '2026-11-30'), 0.00),
        TIMESTAMP '2026-11-30 18:00:00',
        'Corte histórico seed jul-nov 2026';

    RAISE NOTICE 'Seed histórico jul-nov 2026 aplicado. Admin ID: %', v_admin_id;
END $$;

