# Control financiero · Asociación Civil

Sistema web para la administración financiera de una asociación: padrón de miembros, cuotas
ordinarias y cargos extraordinarios, pagos parciales, egresos y cortes de caja por rango de
fechas, con dos perfiles aislados (**ADMIN** y **MIEMBRO**).

- **Backend:** Go + Chi v5, PostgreSQL, JWT con refresh tokens, transacciones ACID.
- **Frontend:** Vite + React 19 + TypeScript + Tailwind CSS v4.

```
backend/    API REST (cmd/, config/, internal/, db/)
frontend/   SPA (src/)
```

## Requisitos

- Go 1.22+
- Node.js 20+
- Docker (para PostgreSQL 17)

## Puesta en marcha

```bash
# 1) Base de datos
cd backend
cp .env.example .env            # ajusta JWT_SECRET y DATABASE_URL
cp db/.env.example db/.env      # credenciales del contenedor (créalo si no existe)
make db-up                      # levanta postgres:17
# En una base nueva:
docker compose -f db/docker-compose.yml --env-file db/.env exec -T postgres \
  psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" < db/ddl.sql
make seed-up                    # 1 administrador + 8 miembros de ejemplo

# 2) API
make run-server                 # http://localhost:8080  (healthz incluido)

# 3) Frontend (otra terminal)
cd ../frontend
npm install
npm run dev                     # http://localhost:5173 (proxy /api → :8080)
```

### Credenciales de ejemplo (`db/seed/001_usuarios.sql`)

| Rol | Usuario | Contraseña |
| --- | --- | --- |
| ADMIN | `cesar.beltran@controlfinanciero.local` | `Password123!` |
| MIEMBRO | `0001` … `0008` (o el correo del seed) | `Password123!` |

### Base de datos existente

`ddl.sql` es la única fuente de verdad del esquema y se aplica manualmente. Si tu base se creó
con una versión anterior, aplica las columnas que agregó el módulo financiero:

```sql
ALTER TABLE cargos  ADD COLUMN IF NOT EXISTS categoria VARCHAR(60) NULL;
ALTER TABLE egresos ADD COLUMN IF NOT EXISTS metodo_pago metodo_pago_enum NOT NULL DEFAULT 'TRANSFERENCIA';
```

### Zona horaria

Los pagos y egresos se sellan con el reloj de la aplicación, y los cortes de caja comparan
fechas locales. Ejecuta el servidor en la zona de la asociación para que el día del corte
coincida con el día real:

```bash
TZ=America/Mazatlan make run-server
```

## API REST (`/api/v1`)

| Método | Ruta | Rol |
| --- | --- | --- |
| POST | `/auth/login`, `/auth/refresh` | público |
| POST | `/auth/logout`, `/auth/password/change` | autenticado |
| GET | `/auth/me` | autenticado |
| GET | `/me/statement`, `/me/payments` | MIEMBRO |
| GET | `/admin/dashboard` | ADMIN |
| GET/POST | `/members`, `/members/{id}/statement` (GET), `/members/{id}` (PATCH) | ADMIN |
| GET/POST | `/charges`, `/charges/monthly`, `/charges/extraordinary` | ADMIN |
| GET | `/charges/monthly/preview?period=YYYY-MM` | ADMIN |
| GET/POST | `/payments` | ADMIN |
| GET/POST | `/expenses` | ADMIN |
| GET/POST | `/cash-cuts`, `/cash-cuts/calculate?fecha_inicio=&fecha_fin=` | ADMIN |

Los miembros nunca reciben datos de otros socios: el backend toma la identidad del JWT
(`/me/...`) y rechaza accesos cruzados con 403.

## Pruebas

```bash
cd backend
go build ./...
go vet ./...
go test ./...        # unitarias (servicios, handlers, middleware, auth)
make test-db         # integración con PostgreSQL real en una base desechable

cd ../frontend
npm run build        # typecheck + build de producción
```
