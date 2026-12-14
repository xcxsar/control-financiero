# Control financiero · Frontend (prototipo)

Vite + React 19 + TypeScript + Tailwind CSS v4.

```bash
npm install
npm run dev        # http://localhost:5173
npm run build      # typecheck + build de producción en dist/
npm run preview
```

En la pantalla inicial eliges un perfil de demostración: **Administrador** o **Miembro** (p. ej. 0142 · Laura Méndez).
Los datos de ejemplo (año 2026) se guardan en `localStorage`; se pueden restablecer desde esa misma pantalla.

## Qué incluye

| Rol | Pantallas |
| --- | --- |
| Administrador | Tablero, Miembros (+ estado de cuenta de cada uno), Cargos (cuotas mensuales y extraordinarios), Pagos y abonos, Egresos, Corte de caja (PDF y CSV/Excel) |
| Miembro | Estado de cuenta y Historial de abonos con recibos — solo lectura |

- **Tema claro/oscuro**: interruptor siempre visible en la barra superior (y en el inicio de sesión). Se recuerda en `localStorage`; la primera vez sigue la preferencia del sistema.
- **Adaptable**: ≥ 1024 px barra lateral completa · 768–1023 px riel de iconos (tableta) · < 768 px barra superior + pestañas inferiores y tablas convertidas en tarjetas (móvil).
- **Tokens**: `src/index.css` replica la colección *Tokens* del archivo de Figma (mismos nombres y colores), con sus equivalentes en oscuro.

## Reglas de negocio implementadas

- Montos en **centavos enteros** (sin errores de punto flotante).
- Estatus del cargo derivado de sus abonos: `PENDIENTE` → `PARCIAL` → `LIQUIDADO` (`src/domain/ledger.ts`).
- Un abono no puede exceder el saldo insoluto; cada abono guarda fecha y hora exactas, método y referencia, y **no existe ninguna acción para editarlo o eliminarlo**.
- Los egresos se descuentan del fondo disponible; se rechazan si lo dejarían en negativo.
- Corte de caja: a) saldo inicial = apertura + ingresos previos − egresos previos; b) ingresos del rango; c) egresos del rango; d) flujo neto; saldo final = a + d.

## Seguridad: importante

`src/store/access.ts` aplica el aislamiento por perfil **en el cliente**: un miembro siempre recibe su propio estado de cuenta, no tiene ninguna acción de escritura, y las rutas de administración muestran «Acceso denegado».
Esto sirve para el prototipo, pero **no protege nada por sí solo**: en producción la sesión debe emitirla el backend y cada endpoint debe validar el rol y que el `memberId` solicitado pertenezca al usuario autenticado (prevención de IDOR). La sesión simulada vive en `src/store/session.tsx`.
