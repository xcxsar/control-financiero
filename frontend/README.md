# Control financiero · Frontend

Vite + React 19 + TypeScript + Tailwind CSS v4. Consume la API REST del backend
(`VITE` no es necesaria: en desarrollo `/api` se proxya a `http://localhost:8080`).

```bash
npm install
npm run dev        # http://localhost:5173
npm run build      # typecheck + build de producción en dist/
npm run preview
```

La sesión se autentica contra la API con JWT (access + refresh); no hay datos locales ni
perfiles simulados. Usa las cuentas del seed del backend (ver README raíz).

## Qué incluye

| Rol | Pantallas |
| --- | --- |
| Administrador | Tablero, Miembros (+ estado de cuenta de cada uno), Cargos (cuotas mensuales y extraordinarios), Pagos y abonos, Egresos, Corte de caja (historial de cierres, PDF y CSV/Excel) |
| Miembro | Estado de cuenta y Historial de abonos con recibos — solo lectura |

- **Tema claro/oscuro**: interruptor siempre visible en la barra superior (y en el inicio de sesión).
- **Adaptable**: ≥ 1024 px barra lateral completa · 768–1023 px riel de iconos (tableta) · < 768 px barra superior + pestañas inferiores y tablas convertidas en tarjetas (móvil).
- **Tokens**: `src/index.css` replica la colección *Tokens* del archivo de Figma (mismos nombres y colores), con sus equivalentes en oscuro.

## Reglas de negocio implementadas

- Montos en **centavos enteros** (sin errores de punto flotante).
- Estatus del cargo derivado de sus abonos: `PENDIENTE` → `PARCIAL` → `LIQUIDADO` (`src/domain/ledger.ts`).
- Un abono no puede exceder el saldo insoluto; cada abono guarda fecha y hora exactas, método y referencia, y **no existe ninguna acción para editarlo o eliminarlo**.
- Los egresos se descuentan del fondo disponible; se rechazan si lo dejarían en negativo.
- Corte de caja: a) saldo inicial = apertura + ingresos previos − egresos previos; b) ingresos del rango; c) egresos del rango; d) flujo neto; saldo final = a + d.

## Seguridad

- La autorización real vive en el backend: JWT, RBAC y validación de propiedad en cada endpoint.
- `src/store/access.ts` refuerza el aislamiento en la UI: un miembro solo consulta `/me/statement`
  con su propio token y las rutas de administración muestran «Acceso denegado».
- El cambio de contraseña revoca todas las sesiones y obliga a iniciar sesión de nuevo.
