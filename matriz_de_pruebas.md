# Matriz de Pruebas de Seguridad y Cuadre Financiero

**Proyecto:** Control Financiero · Asociación Civil (sistema web de cuotas, pagos, egresos y cortes de caja)
**Elaboró:** César David Beltrán Loredo
**Fecha de ejecución:** 17 de diciembre de 2026
**Versión del código:** commit `8267239`

Esta matriz da la evidencia que pide la entrega:

| Inciso | Requisito | Caso | Resultado |
| --- | --- | --- | --- |
| (a) | Bloqueo de acceso cruzado entre miembros | PS-01 | Aprobado (13/13) |
| (b) | Liquidación de cargos en múltiples parcialidades | PF-01 | Aprobado (10/10) |
| (c) | Descuento de egresos sobre el fondo acumulado | PF-02 | Aprobado (10/10) |
| (d) | Cuadre exacto del corte de caja en un rango de fechas | PF-03 | Aprobado (13/13) |

---

## 1. Entorno de pruebas

| Elemento | Valor |
| --- | --- |
| Backend | Go 1.27.5 · Chi v5 · JWT (access + refresh con revocación por `jti`) |
| Base de datos | PostgreSQL 17.12 (Docker). Base desechable `control-financiero-matriz` creada con `db/ddl.sql` + `db/seed/001_usuarios.sql`. La base de trabajo no se tocó |
| Frontend | Vite + React 19 + TypeScript en `http://localhost:5173` (proxy `/api` → `:8080`) |
| Servidor | `TZ=America/Mazatlan`, API en `http://localhost:8080/api/v1` |
| Navegador | Google Chrome en modo headless, 1440 × 900, zona `America/Mazatlan` |

**Cómo se ejecutó:** cada caso empieza con las tablas de movimientos vacías
(`TRUNCATE detalle_pagos, pagos, egresos, cortes_caja, cargos`). Después un script llama a
la API real con los tokens del administrador y de los socios, y compara cada respuesta con
el resultado esperado. Las capturas de pantalla se tomaron en la aplicación web, entrando
con el formulario de inicio de sesión de cada usuario, sobre el mismo estado de la base.
Las figuras con fondo oscuro muestran las peticiones y respuestas que se grabaron en esa
ejecución.

Material en [`evidencias/`](evidencias/):
- `fig01…fig29_*.png`: capturas citadas en esta matriz.
- `api/*.json`: todas las peticiones y respuestas de cada caso, con los tokens omitidos.
- `corte-de-caja_2026-11-01_2026-11-30.csv`: el CSV que se descargó desde la pantalla de corte.
- `scripts/`: los scripts que ejecutan los casos (`run_cases.py`), toman las capturas
  (`shot.mjs`) y generan las figuras de la API (`render_api.py`, `shot_html.mjs`).

### Pruebas automáticas del proyecto

| Comando | Resultado |
| --- | --- |
| `go build ./...` y `go vet ./...` | Sin errores |
| `go test ./...` | **19 pruebas aprobadas**, 0 fallidas |
| `make test-db` (integración con PostgreSQL real) | **Aprobada** (`TestFinanceRepositoryIntegration`) |

| Prueba automática | Inciso que respalda |
| --- | --- |
| `TestFinanceRoleAndIDOREnforcement` | (a) |
| `TestFinanceHTTPRoutesRoleAndACID` | (a), (c) |
| `TestAuthMiddlewareAndRequireRole` | (a) |
| `TestJWTRejectsWrongSecret`, `TestJWTRejectsInvalidRoleAndAlgNone` | (a) |
| `TestFinancePaymentsExpensesAndCashCutFormulas` | (b), (c), (d) |
| `TestFinanceRepositoryIntegration` | (b), (c), (d) |

### Datos de prueba

Contraseña de todas las cuentas: `Password123!`

| Alias | Usuario | Nombre | Rol | Núm. socio | Cuota base |
| --- | --- | --- | --- | --- | --- |
| Admin | `cesar.beltran@controlfinanciero.local` | César David Beltrán Loredo | ADMIN | — | — |
| Socio 1 | `paola.garcia@controlfinanciero.local` / `0001` | Paola García Félix | MIEMBRO | 0001 | $650.00 |
| Socio 2 | `omar.delangel@controlfinanciero.local` / `0002` | Omar Del Angel Villa | MIEMBRO | 0002 | $650.00 |

> La API devuelve los montos como texto decimal sin ceros finales (por ejemplo `"500"`
> en lugar de `"500.00"`). En las tablas se escriben con dos decimales.

---

## 2. PS-01 · Bloqueo de acceso cruzado entre miembros (inciso a)

**Objetivo:** demostrar que un miembro solo puede ver su propia información y que no puede
llegar a datos de otro socio ni a funciones de administrador.

**Diseño que se prueba:** las rutas de miembro (`/me/statement`, `/me/payments`) no reciben
ningún id, porque la identidad sale siempre del JWT. Las rutas de administración pasan por
`RequireRole(ADMIN)`.

| Paso | Acción | Resultado esperado | Resultado obtenido | Estado |
| --- | --- | --- | --- | --- |
| 1 | El admin crea un cargo extraordinario de $500.00 al Socio 1 y uno de $700.00 al Socio 2, y registra un abono de $100.00 del Socio 2 | 201 en las tres peticiones | 201 / 201 / 201 | Aprobado |
| 2 | El Socio 1 inicia sesión (`POST /auth/login`) | 200, rol MIEMBRO | 200, rol MIEMBRO | Aprobado |
| 3 | El Socio 1 pide `GET /me/statement` | 200, socio 0001, solo su cargo de $500.00 | 200, socio 0001, cargos `[500]` | Aprobado |
| 4 | El Socio 1 pide `GET /me/payments` | 200, sin pagos (el único pago es del Socio 2) | 200, 0 pagos | Aprobado |
| 5 | El Socio 1 intenta cambiar de identidad: `GET /me/statement?id_usuario={Socio 2}` | 200 con **sus** datos, el parámetro se ignora | 200, socio 0001, cargos `[500]` | Aprobado |
| 6 | El Socio 1 pide `GET /members/{Socio 2}/statement` | 403, sin datos del otro socio | 403 «no tienes permisos para realizar esta acción» | Aprobado |
| 7 | El Socio 1 hace GET a las 8 rutas de admin: `/admin/dashboard`, `/members`, `/charges`, `/payments`, `/expenses`, `/cash-cuts`, `/cash-cuts/calculate`, `/charges/monthly/preview` | 403 en todas | 403 en las 8 | Aprobado |
| 8 | El Socio 1 intenta escribir: `POST /members`, `PATCH /members/{id}`, `POST /charges/monthly`, `POST /charges/extraordinary`, `POST /payments`, `POST /expenses`, `POST /cash-cuts` | 403 en todas, sin cambios en la base | 403 en las 7; la base sigue con 2 cargos y 1 pago | Aprobado |
| 9 | El admin pide `GET /me/statement` (ruta exclusiva de miembro) | 403 | 403 | Aprobado |
| 10 | Petición sin encabezado `Authorization` | 401 | 401 «no autorizado» | Aprobado |
| 11 | Token alterado: rol cambiado a ADMIN sin volver a firmar, y token con `alg: none` | 401 / 401 | 401 / 401 | Aprobado |
| 12 | El Socio 1 cierra sesión y reutiliza el mismo access token | 401 (el `jti` queda revocado) | logout 200, luego 401 | Aprobado |
| 13 | En la aplicación web, el Socio 1 abre a mano `#/admin/miembros` | La pantalla de admin no muestra datos | Pantalla «Acceso denegado · Esta sección es exclusiva del administrador del sitio» | Aprobado |

### Evidencia

![Figura 1](evidencias/fig01_ps01_admin_cargos.png)
*Figura 1. Paso 1: el admin ve los dos cargos: $500.00 del Socio 1 (PENDIENTE) y $700.00 del Socio 2 con el abono de $100.00 (PARCIAL).*

![Figura 2](evidencias/fig02_ps01_login_socio1.png)
*Figura 2. Paso 2: inicio de sesión del Socio 1.*

![Figura 3](evidencias/fig03_ps01_socio1_estado_cuenta.png)
*Figura 3. Paso 3: «Estado de cuenta» del Socio 1. Solo aparece su cargo de $500.00 y no tiene abonos.*

![Figura 4](evidencias/fig04_ps01_socio1_abonos.png)
*Figura 4. Paso 4: «Historial de abonos» del Socio 1, vacío.*

![Figura 5](evidencias/fig05_ps01_socio2_estado_cuenta.png)
*Figura 5. Comparación: el Socio 2 ve solo su cargo de $700.00 y su abono de $100.00.*

![Figura 6](evidencias/fig06_api_ps01_idor.png)
*Figura 6. Pasos 5 y 6: el parámetro `id_usuario` se ignora, y la ruta de admin sobre el Socio 2 responde 403.*

![Figura 7](evidencias/fig07_api_ps01_admin.png)
*Figura 7. Pasos 7 y 8: las 15 rutas de administrador responden 403 al token de MIEMBRO.*

![Figura 8](evidencias/fig08_api_ps01_tokens.png)
*Figura 8. Pasos 9 a 12: admin en ruta de miembro (403), sin token (401), tokens alterados (401) y token reutilizado tras cerrar sesión (401).*

![Figura 9](evidencias/fig09_ps01_socio1_ruta_admin.png)
*Figura 9. Paso 13: el Socio 1 intenta abrir una pantalla de administrador desde el navegador.*

**Conclusión:** un socio solo puede leer su propia información. El servidor toma la
identidad del token y no de parámetros que mande el cliente. Todas las rutas de
administración rechazan a los miembros, y los tokens alterados o revocados no sirven.

---

## 3. PF-01 · Liquidación de un cargo en múltiples parcialidades (inciso b)

**Objetivo:** demostrar que un cargo se puede pagar en varios abonos, que el saldo y el
estatus se actualizan bien en cada uno, sin errores de redondeo, y que no se puede pagar de más.

**Diseño que se prueba:** `RegisterPaymentTx` bloquea el cargo (`SELECT … FOR UPDATE`),
valida el saldo y actualiza `monto_pagado`, `saldo_pendiente` y `estatus` en la misma
transacción. La tabla tiene el `CHECK (saldo_pendiente = monto_total - monto_pagado)`.

**Datos:** cargo extraordinario de **$300.00** («Cuota extraordinaria techumbre») al Socio 1.

| Paso | Acción | Resultado esperado | Resultado obtenido | Estado |
| --- | --- | --- | --- | --- |
| 1 | Abono 1 de $100.00 en efectivo | 201; pagado 100.00, saldo 200.00, PARCIAL | 201; pagado 100.00, saldo 200.00, PARCIAL | Aprobado |
| 2 | Abono 2 de $120.00 por transferencia (SPEI 20261217-01) | 201; pagado 220.00, saldo 80.00, PARCIAL | 201; pagado 220.00, saldo 80.00, PARCIAL | Aprobado |
| 3 | Abono 3 de $80.00 con tarjeta (AUT 448812) | 201; pagado 300.00, saldo 0.00, LIQUIDADO | 201; pagado 300.00, saldo 0.00, LIQUIDADO | Aprobado |
| 4 | Abono extra de $0.01 al cargo ya liquidado | 422; el cargo no cambia | 422 «el cargo no pertenece al miembro o ya está liquidado»; saldo 0.00 | Aprobado |
| 5 | Abono de $700.00 a la cuota de diciembre (saldo $650.00) | 422; el saldo sigue en 650.00 | 422 «el monto abonado excede el saldo pendiente del cargo»; saldo 650.00 | Aprobado |
| 6 | `monto_total_recibido` 500.00 con detalles que suman 300.00 | 400 | 400 «la suma de detalles no coincide con el monto total recibido» | Aprobado |
| 7 | Abono con 3 decimales (`10.005`) | 400 | 400 «cada monto abonado debe ser mayor a cero con máximo 2 decimales» | Aprobado |
| 8 | Abono a nombre del Socio 2 aplicado a un cargo del Socio 1 | 422 | 422 «el cargo no pertenece al miembro o ya está liquidado» | Aprobado |
| 9 | Pago por transferencia sin referencia | 400 | 400 «captura la referencia del pago (SPEI, autorización, etc.)» | Aprobado |
| 10 | El Socio 1 consulta su estado de cuenta y sus pagos | Cargo LIQUIDADO con saldo 0.00; 3 recibos que suman 300.00 | LIQUIDADO, saldo 0.00; 3 recibos = 300.00 | Aprobado |

### Evidencia

![Figura 10](evidencias/fig10_pf01_socio1_abono1.png)
*Figura 10. Paso 1: después del primer abono, el Socio 1 ve el cargo de $300.00 con $100.00 abonado, saldo $200.00 y estatus PARCIAL.*

![Figura 11](evidencias/fig11_pf01_socio1_abono2.png)
*Figura 11. Paso 2: después del segundo abono, pagado $220.00, saldo $80.00 y estatus PARCIAL.*

![Figura 12](evidencias/fig12_pf01_socio1_abono3_liquidado.png)
*Figura 12. Paso 3: después del tercer abono, el cargo queda LIQUIDADO con saldo $0.00. La cuota de diciembre de $650.00 (paso 5) aparece PENDIENTE y sin cambios.*

![Figura 13](evidencias/fig13_api_pf01_rechazos.png)
*Figura 13. Pasos 4 a 9: abonos rechazados, con el cuerpo enviado y la respuesta del servidor.*

![Figura 14](evidencias/fig14_pf01_socio1_historial_abonos.png)
*Figura 14. Paso 10: historial de abonos del Socio 1, con los recibos R-1, R-2 y R-3 que suman $300.00.*

![Figura 15](evidencias/fig15_pf01_admin_cargos.png)
*Figura 15. Panel del admin: el cargo extraordinario está LIQUIDADO y las cuotas de diciembre están PENDIENTES.*

![Figura 16](evidencias/fig16_pf01_admin_pagos.png)
*Figura 16. Panel del admin: historial de pagos. Solo se registraron los tres abonos válidos.*

**Conclusión:** los abonos se acumulan sin errores de redondeo, el estatus pasa de
PENDIENTE a PARCIAL y luego a LIQUIDADO, y el sistema rechaza los sobrepagos, los pagos a
cargos liquidados o ajenos y los montos mal formados, sin dejar cambios parciales.

> El sistema no tiene cancelación de pagos (los recibos son inmutables), así que esa prueba no aplica.

---

## 4. PF-02 · Descuento de egresos sobre el fondo acumulado (inciso c)

**Objetivo:** demostrar que cada egreso se descuenta del fondo acumulado global y que no se
puede gastar más de lo disponible.

**Diseño que se prueba:** el fondo es la vista `vw_saldo_acumulado_global`
(Σ pagos − Σ egresos). `RegisterExpenseTx` toma un `pg_advisory_xact_lock`, consulta el
fondo y rechaza el egreso si el monto es mayor al disponible.

**Datos:** se recaudan $400.00 ($250.00 del Socio 1 + $150.00 del Socio 2) y no hay egresos.

| Paso | Acción | Resultado esperado | Resultado obtenido | Estado |
| --- | --- | --- | --- | --- |
| 1 | Consultar el fondo (`GET /expenses` → `global`) | Recaudado 400.00 / gastado 0.00 / disponible 400.00 | 400.00 / 0.00 / 400.00 | Aprobado |
| 2 | El admin registra un egreso de $150.00 («Energía eléctrica») | 201 | 201 | Aprobado |
| 3 | Consultar el fondo de nuevo | 400.00 / 150.00 / **250.00** | 400.00 / 150.00 / 250.00 | Aprobado |
| 4 | Egreso de $250.01, un centavo más que el fondo | 422; el fondo sigue en 250.00 | 422 «fondos insuficientes en el saldo acumulado global»; fondo 250.00 | Aprobado |
| 5 | Egreso de exactamente $250.00 | 201; fondo **0.00** | 201; fondo 0.00 | Aprobado |
| 6 | Egreso de $0.01 con el fondo en 0.00 | 422 | 422 «fondos insuficientes en el saldo acumulado global» | Aprobado |
| 7 | Egreso con fecha futura (18/12/2026) | 400 | 400 «la fecha del egreso no puede ser futura» | Aprobado |
| 8 | Un socio intenta registrar un egreso | 403 | 403 | Aprobado |
| 9 | Tablero del admin (`GET /admin/dashboard`) | 400.00 / 400.00 / 0.00 | 400.00 / 400.00 / 0.00 | Aprobado |
| 10 | En la pantalla «Egresos», con el fondo en $250.00, se intenta un egreso de $250.01 | La pantalla lo bloquea y no se guarda | Mensaje «Excede el fondo disponible.»; la base sigue con 1 egreso de $150.00 | Aprobado |

### Evidencia

![Figura 17](evidencias/fig17_pf02_egresos_paso1.png)
*Figura 17. Paso 1: pantalla «Egresos» antes del primer egreso. Saldo neto disponible: $400.00.*

![Figura 18](evidencias/fig18_pf02_egresos_paso3.png)
*Figura 18. Paso 3: después del egreso de $150.00, el disponible baja a $250.00.*

![Figura 19](evidencias/fig19_api_pf02_fondo.png)
*Figura 19. Pasos 1 a 5: respuestas de la API con el fondo antes y después de cada egreso, y el rechazo de $250.01.*

![Figura 20](evidencias/fig20_pf02_ui_egreso_excede.png)
*Figura 20. Paso 10: la pantalla bloquea el egreso de $250.01 con el mensaje «Excede el fondo disponible.».*

![Figura 21](evidencias/fig21_api_pf02_rechazos.png)
*Figura 21. Pasos 6 a 8: egreso sin fondos (422), con fecha futura (400) y hecho por un socio (403).*

![Figura 22](evidencias/fig22_pf02_egresos_final.png)
*Figura 22. Estado final de «Egresos»: $400.00 gastados y fondo en $0.00.*

![Figura 23](evidencias/fig23_pf02_tablero_final.png)
*Figura 23. Paso 9: tablero del admin con recaudado $400.00, gastado $400.00 y disponible $0.00.*

**Conclusión:** cada egreso se descuenta al momento del fondo acumulado. El sistema
permite gastar exactamente lo disponible, pero ni un centavo más, así que el fondo nunca
queda negativo. Lo valida tanto la pantalla como el servidor.

---

## 5. PF-03 · Cuadre exacto del corte de caja en un rango de fechas (inciso d)

**Objetivo:** demostrar que el corte de caja calcula exactamente el saldo inicial, los
ingresos, los egresos y el saldo final de un rango de fechas, incluyendo los movimientos de
los días límite y dejando fuera los de antes y después.

**Fórmula:** `saldo_final = saldo_inicial + ingresos_periodo − egresos_periodo`. El saldo
inicial es todo lo anterior a `fecha_inicio`, y el rango es cerrado por fecha local
(`DATE(fecha) BETWEEN fecha_inicio AND fecha_fin`).

**Preparación:** en una base limpia se registraron por la API los pagos y egresos de la
tabla. Los egresos aceptan una fecha pasada directamente. Los pagos se sellan con el reloj
de la aplicación, así que después de registrarlos por la API se ajustó `pagos.fecha_pago`
con SQL en la base de prueba a la fecha y hora indicadas.

| Fecha (2026) | Movimiento | Monto | ¿Entra al rango 01/nov – 30/nov? |
| --- | --- | --- | --- |
| 15/oct 10:00 | Pago (efectivo) R-1 | +1,000.00 | No (saldo inicial) |
| 20/oct | Egreso FAC-1020 | −200.00 | No (saldo inicial) |
| 01/nov 00:00 | Pago (efectivo) R-2 | +500.00 | Sí (límite inicial) |
| 10/nov | Egreso FAC-1110 | −120.00 | Sí |
| 15/nov 12:30 | Pago (transferencia) R-3 | +300.00 | Sí |
| 30/nov | Egreso FAC-1130 | −80.00 | Sí |
| 30/nov 23:59 | Pago (tarjeta) R-4 | +150.00 | Sí (límite final) |
| 01/dic 00:00 | Pago (efectivo) R-5 | +400.00 | No (después del rango) |
| 02/dic | Egreso FAC-1202 | −90.00 | No (después del rango) |

| Paso | Acción | Resultado esperado | Resultado obtenido | Estado |
| --- | --- | --- | --- | --- |
| 1 | `GET /cash-cuts/calculate?fecha_inicio=2026-11-01&fecha_fin=2026-11-30` | Saldo inicial **800.00** (1,000 − 200) | 800.00 | Aprobado |
| 2 | — | Ingresos **950.00** (500 + 300 + 150) | 950.00 | Aprobado |
| 3 | — | Egresos **200.00** (120 + 80) | 200.00 | Aprobado |
| 4 | — | Flujo neto **750.00** | 750.00 | Aprobado |
| 5 | — | Saldo final **1,550.00** (800 + 950 − 200) | 1,550.00 | Aprobado |
| 6 | — | Por método: efectivo 500.00, transferencia 300.00, tarjeta 150.00 | Efectivo 500.00, transferencia 300.00, tarjeta 150.00 | Aprobado |
| 7 | Corte siguiente: `fecha_inicio=2026-12-01&fecha_fin=2026-12-17` | Saldo inicial = saldo final de noviembre (1,550.00); ingresos 400.00; egresos 90.00; final 1,860.00 | 1,550.00 / 400.00 / 90.00 / 1,860.00 | Aprobado |
| 8 | Fondo global (`GET /expenses` → `global`) | 2,350.00 / 490.00 / **1,860.00** (igual al saldo final del paso 7) | 2,350.00 / 490.00 / 1,860.00 | Aprobado |
| 9 | Guardar el corte de noviembre (`POST /cash-cuts`) y listarlo | 201; el registro guarda 800 / 950 / 200 / 1,550 | 201; 800.00 / 950.00 / 200.00 / 1,550.00 | Aprobado |
| 10 | Exportar el corte de noviembre con el botón «CSV / Excel» | Mismos totales; abre en Excel con acentos (BOM UTF-8) | Mismos totales; el archivo inicia con `EF BB BF` (BOM UTF-8) | Aprobado |
| 11 | Rango invertido: `fecha_inicio=2026-11-30&fecha_fin=2026-11-01` | 400 | 400 «la fecha inicial no puede ser posterior a la final» | Aprobado |
| 12 | Fecha final futura (`fecha_fin=2026-12-18`) | 400 | 400 «la fecha final no puede ser posterior a hoy» | Aprobado |
| 13 | Fecha con formato incorrecto (`fecha_inicio=01-11-2026`) | 400 | 400 «fecha inicial inválida (usa formato YYYY-MM-DD)» | Aprobado |

### Evidencia

![Figura 24](evidencias/fig24_pf03_admin_pagos.png)
*Figura 24. Pagos registrados con sus fechas y horas, incluidos los de los límites (01/11 00:00 y 30/11 23:59).*

![Figura 25](evidencias/fig25_api_pf03_noviembre.png)
*Figura 25. Pasos 1 a 6: respuesta de la API para el corte del 1 al 30 de noviembre.*

![Figura 26](evidencias/fig26_pf03_corte_noviembre.png)
*Figura 26. Pantalla «Corte de caja» de noviembre: $800.00 + $950.00 − $200.00 = $1,550.00, con el detalle por método, miembro y concepto, y el cierre guardado (paso 9).*

![Figura 27](evidencias/fig27_api_pf03_diciembre.png)
*Figura 27. Pasos 7 a 9: el corte de diciembre empieza en $1,550.00, el fondo global es $1,860.00 y el cierre de noviembre quedó guardado.*

![Figura 28](evidencias/fig28_pf03_corte_diciembre.png)
*Figura 28. Paso 7: pantalla del corte del 1 al 17 de diciembre: $1,550.00 + $400.00 − $90.00 = $1,860.00.*

![Figura 29](evidencias/fig29_api_pf03_rechazos.png)
*Figura 29. Pasos 11 a 13: rango invertido, fecha futura y formato inválido, todos rechazados con 400.*

El CSV descargado en el paso 10 está en
[`evidencias/corte-de-caja_2026-11-01_2026-11-30.csv`](evidencias/corte-de-caja_2026-11-01_2026-11-30.csv).

**Conclusión:** el corte cuadra al centavo. Incluye los movimientos de los días límite,
deja fuera los anteriores (que forman el saldo inicial) y los posteriores. Cada corte
empieza donde terminó el anterior, y el último corte coincide con el fondo global.

---

## 6. Observaciones

No se encontraron fallas en los cuatro requisitos evaluados. Durante la ejecución se
vieron dos detalles de presentación que no afectan los montos:

1. **Hora del cierre guardado.** En «Cierres guardados» el corte aparece como
   `18/12/2026 06:46` aunque se guardó el 17/12/2026 a las 23:46 hora local (Figura 26).
   `cortes_caja.fecha_cierre` toma `NOW()` de PostgreSQL (UTC), mientras que pagos y
   egresos usan el reloj local de la aplicación. Los saldos del cierre son correctos.
2. **Campos de fecha del corte.** Con 1440 px de ancho, los campos «Fecha inicial» y
   «Fecha final» se ven recortados (`11/2026`). El periodo completo sí aparece en el texto
   «Periodo del 1 de noviembre de 2026 al 30 de noviembre de 2026».
