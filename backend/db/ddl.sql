-- Creación de Tipos Enumerados
CREATE TYPE rol_usuario AS ENUM ('ADMIN', 'MIEMBRO');
CREATE TYPE tipo_cargo_enum AS ENUM ('CUOTA_MENSUAL', 'EXTRAORDINARIO');
CREATE TYPE estatus_cargo_enum AS ENUM ('PENDIENTE', 'PARCIAL', 'LIQUIDADO');
CREATE TYPE metodo_pago_enum AS ENUM ('EFECTIVO', 'TRANSFERENCIA', 'TARJETA');

-- Creación de Tablas
CREATE TABLE usuarios (
    id_usuario INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    numero_socio VARCHAR(20) UNIQUE,
    nombre_completo VARCHAR(120) NOT NULL,
    correo VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    rol rol_usuario NOT NULL DEFAULT 'MIEMBRO',
    cuota_mensual_base DECIMAL(10, 2) NOT NULL DEFAULT 0.00 CHECK (cuota_mensual_base >= 0),
    activo BOOLEAN NOT NULL DEFAULT TRUE,
    fecha_registro TIMESTAMP NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE usuarios IS 'Administradores y Miembros de la Asociación';
COMMENT ON COLUMN usuarios.numero_socio IS 'Matrícula o clave interna del miembro (NULL para admin si aplica)';

CREATE TABLE cargos (
    id_cargo INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    id_usuario INTEGER NOT NULL,
    tipo_cargo tipo_cargo_enum NOT NULL,
    concepto VARCHAR(150) NOT NULL,
    categoria VARCHAR(60) NULL,
    periodo_mes SMALLINT NULL CHECK (periodo_mes BETWEEN 1 AND 12),
    periodo_anio SMALLINT NULL CHECK (periodo_anio >= 2000),
    monto_total DECIMAL(10, 2) NOT NULL CHECK (monto_total >= 0),
    monto_pagado DECIMAL(10, 2) NOT NULL DEFAULT 0.00 CHECK (monto_pagado >= 0),
    saldo_pendiente DECIMAL(10, 2) NOT NULL CHECK (saldo_pendiente >= 0),
    estatus estatus_cargo_enum NOT NULL DEFAULT 'PENDIENTE',
    fecha_emision DATE NOT NULL DEFAULT CURRENT_DATE,
    fecha_vencimiento DATE NULL,
    CONSTRAINT fk_cargos_usuario
        FOREIGN KEY (id_usuario) REFERENCES usuarios (id_usuario)
        ON UPDATE CASCADE ON DELETE RESTRICT,
    CONSTRAINT chk_cargos_saldo
        CHECK (saldo_pendiente = monto_total - monto_pagado)
);

COMMENT ON TABLE cargos IS 'Cuotas Mensuales y Cargos Extraordinarios asignados a los miembros';

CREATE TABLE pagos (
    id_pago INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    id_usuario INTEGER NOT NULL,
    registrado_por INTEGER NOT NULL,
    fecha_pago TIMESTAMP NOT NULL DEFAULT NOW(),
    monto_total_recibido DECIMAL(10, 2) NOT NULL CHECK (monto_total_recibido > 0),
    metodo_pago metodo_pago_enum NOT NULL,
    referencia VARCHAR(80) NULL,
    CONSTRAINT fk_pagos_miembro
        FOREIGN KEY (id_usuario) REFERENCES usuarios (id_usuario)
        ON UPDATE CASCADE ON DELETE RESTRICT,
    CONSTRAINT fk_pagos_admin
        FOREIGN KEY (registrado_por) REFERENCES usuarios (id_usuario)
        ON UPDATE CASCADE ON DELETE RESTRICT
);

COMMENT ON TABLE pagos IS 'Encabezado de Recibos / Entradas de Dinero';

CREATE TABLE detalle_pagos (
    id_detalle INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    id_pago INTEGER NOT NULL,
    id_cargo INTEGER NOT NULL,
    monto_abonado DECIMAL(10, 2) NOT NULL CHECK (monto_abonado > 0),
    CONSTRAINT fk_detalle_pago
        FOREIGN KEY (id_pago) REFERENCES pagos (id_pago)
        ON UPDATE CASCADE ON DELETE CASCADE,
    CONSTRAINT fk_detalle_cargo
        FOREIGN KEY (id_cargo) REFERENCES cargos (id_cargo)
        ON UPDATE CASCADE ON DELETE RESTRICT
);

COMMENT ON TABLE detalle_pagos IS 'Aplicación de Parcialidades a Cargos';

CREATE TABLE egresos (
    id_egreso INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    registrado_por INTEGER NOT NULL,
    concepto VARCHAR(150) NOT NULL,
    categoria VARCHAR(60) NOT NULL,
    monto DECIMAL(10, 2) NOT NULL CHECK (monto > 0),
    fecha_egreso TIMESTAMP NOT NULL DEFAULT NOW(),
    comprobante_ref VARCHAR(100) NULL,
    metodo_pago metodo_pago_enum NOT NULL DEFAULT 'TRANSFERENCIA',
    CONSTRAINT fk_egresos_admin
        FOREIGN KEY (registrado_por) REFERENCES usuarios (id_usuario)
        ON UPDATE CASCADE ON DELETE RESTRICT
);

COMMENT ON TABLE egresos IS 'Gastos Operativos de la Asociación';

CREATE TABLE cortes_caja (
    id_corte INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    registrado_por INTEGER NOT NULL,
    fecha_inicio TIMESTAMP NOT NULL,
    fecha_fin TIMESTAMP NOT NULL,
    saldo_inicial DECIMAL(10, 2) NOT NULL,
    ingresos_periodo DECIMAL(10, 2) NOT NULL DEFAULT 0.00,
    egresos_periodo DECIMAL(10, 2) NOT NULL DEFAULT 0.00,
    saldo_final DECIMAL(10, 2) NOT NULL,
    fecha_cierre TIMESTAMP NOT NULL DEFAULT NOW(),
    observaciones TEXT NULL,
    CONSTRAINT fk_cortes_admin
        FOREIGN KEY (registrado_por) REFERENCES usuarios (id_usuario)
        ON UPDATE CASCADE ON DELETE RESTRICT,
    CONSTRAINT chk_cortes_fechas
        CHECK (fecha_fin >= fecha_inicio)
);

COMMENT ON TABLE cortes_caja IS 'Tabla opcional para auditoría de cierres de caja';

-- Creación de Índices
CREATE INDEX idx_cargos_usuario ON cargos (id_usuario);
CREATE INDEX idx_cargos_estatus ON cargos (estatus);
CREATE INDEX idx_pagos_usuario ON pagos (id_usuario);
CREATE INDEX idx_pagos_fecha ON pagos (fecha_pago);
CREATE INDEX idx_detalle_pagos_pago ON detalle_pagos (id_pago);
CREATE INDEX idx_detalle_pagos_cargo ON detalle_pagos (id_cargo);
CREATE INDEX idx_egresos_fecha ON egresos (fecha_egreso);

-- Vista para consultar el Saldo Acumulado Global (Fondo Disponible Actual)
CREATE OR REPLACE VIEW vw_saldo_acumulado_global AS
SELECT
    COALESCE((SELECT SUM(monto_total_recibido) FROM pagos), 0.00) AS total_ingresos,
    COALESCE((SELECT SUM(monto) FROM egresos), 0.00) AS total_egresos,
    COALESCE((SELECT SUM(monto_total_recibido) FROM pagos), 0.00) -
    COALESCE((SELECT SUM(monto) FROM egresos), 0.00) AS saldo_acumulado_global;

-- Función auxiliar para calcular el resumen de Corte de Caja en un rango [p_fecha_inicio, p_fecha_fin]
CREATE OR REPLACE FUNCTION fn_calcular_corte_caja(p_fecha_inicio DATE, p_fecha_fin DATE)
RETURNS TABLE (
    saldo_inicial DECIMAL(10, 2),
    ingresos_periodo DECIMAL(10, 2),
    egresos_periodo DECIMAL(10, 2),
    saldo_final DECIMAL(10, 2)
) AS $$
DECLARE
    v_saldo_inicial DECIMAL(10, 2);
    v_ingresos DECIMAL(10, 2);
    v_egresos DECIMAL(10, 2);
BEGIN
    -- Saldo Inicial previo a p_fecha_inicio
    SELECT
        COALESCE((SELECT SUM(monto_total_recibido) FROM pagos WHERE DATE(fecha_pago) < p_fecha_inicio), 0.00) -
        COALESCE((SELECT SUM(monto) FROM egresos WHERE DATE(fecha_egreso) < p_fecha_inicio), 0.00)
    INTO v_saldo_inicial;

    -- Ingresos del Periodo [p_fecha_inicio, p_fecha_fin]
    SELECT COALESCE(SUM(monto_total_recibido), 0.00)
    INTO v_ingresos
    FROM pagos
    WHERE DATE(fecha_pago) BETWEEN p_fecha_inicio AND p_fecha_fin;

    -- Egresos del Periodo [p_fecha_inicio, p_fecha_fin]
    SELECT COALESCE(SUM(monto), 0.00)
    INTO v_egresos
    FROM egresos
    WHERE DATE(fecha_egreso) BETWEEN p_fecha_inicio AND p_fecha_fin;

    RETURN QUERY SELECT
        v_saldo_inicial,
        v_ingresos,
        v_egresos,
        (v_saldo_inicial + v_ingresos - v_egresos);
END;
$$ LANGUAGE plpgsql;

-- Tablas de Autenticación JWT, Refresh Tokens, Revocación y Límites de Intentos
CREATE TABLE refresh_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_usuario INTEGER NOT NULL REFERENCES usuarios(id_usuario) ON DELETE CASCADE,
    token_hash CHAR(64) UNIQUE NOT NULL,
    family_id UUID NOT NULL,
    replaced_by UUID REFERENCES refresh_tokens(id) ON DELETE SET NULL,
    revoked BOOLEAN NOT NULL DEFAULT FALSE,
    revoked_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT refresh_tokens_revoked_state
        CHECK (
            (revoked AND revoked_at IS NOT NULL)
            OR (NOT revoked AND revoked_at IS NULL)
        )
);

CREATE INDEX idx_refresh_tokens_usuario ON refresh_tokens (id_usuario);
CREATE INDEX idx_refresh_tokens_family_id ON refresh_tokens (family_id);
CREATE INDEX idx_refresh_tokens_expires_at ON refresh_tokens (expires_at);

CREATE TABLE revoked_access_tokens (
    jti UUID PRIMARY KEY,
    id_usuario INTEGER NOT NULL REFERENCES usuarios(id_usuario) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_revoked_access_tokens_expires_at ON revoked_access_tokens (expires_at);

CREATE TABLE user_access_revocations (
    id_usuario INTEGER PRIMARY KEY REFERENCES usuarios(id_usuario) ON DELETE CASCADE,
    revoked_before TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE login_attempts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_key TEXT NOT NULL,
    ip TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    cleared_at TIMESTAMPTZ
);

CREATE INDEX idx_login_attempts_account_created ON login_attempts (account_key, created_at);
CREATE INDEX idx_login_attempts_ip_created ON login_attempts (ip, created_at);

CREATE TABLE password_attempts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_usuario INTEGER NOT NULL REFERENCES usuarios(id_usuario) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_password_attempts_usuario_created ON password_attempts (id_usuario, created_at);
