.PHONY: db-up db-down db-ps db-logs db-shell seed-up build vet test test-db run-server

DB_COMPOSE := docker compose -f db/docker-compose.yml --env-file db/.env
SEED_DIR := db/seed
TEST_DB := control-financiero-test
PSQL_CMD := set -a; . ./db/.env; set +a; $(DB_COMPOSE) exec -T postgres psql -v ON_ERROR_STOP=1 --single-transaction -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"

db-up:
	@$(DB_COMPOSE) up -d --wait

db-down:
	@$(DB_COMPOSE) down

db-ps:
	@$(DB_COMPOSE) ps

db-logs:
	@$(DB_COMPOSE) logs -f --tail=50

db-shell:
	@set -a; . ./db/.env; set +a; $(DB_COMPOSE) exec postgres psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"

seed-up:
	@files=$$(ls -1 $(SEED_DIR)/*.sql 2>/dev/null | LC_ALL=C sort); \
	if [ -z "$$files" ]; then echo "No hay archivos de seed en $(SEED_DIR)."; exit 0; fi; \
	for f in $$files; do \
		echo "==> $$f"; \
		$(PSQL_CMD) < "$$f" || exit 1; \
	done
	@echo "Seeds aplicados correctamente."

build:
	@go build ./...

vet:
	@go vet ./...

test:
	@go test ./...

# Crea una base desechable (control-financiero-test), aplica DDL + seed y corre
# las pruebas de integración con PostgreSQL. No toca la base de trabajo.
test-db:
	@set -a; . ./db/.env; set +a; \
	$(DB_COMPOSE) exec -T postgres psql -U "$$POSTGRES_USER" -d postgres -c "DROP DATABASE IF EXISTS \"$(TEST_DB)\";" && \
	$(DB_COMPOSE) exec -T postgres psql -U "$$POSTGRES_USER" -d postgres -c "CREATE DATABASE \"$(TEST_DB)\";" && \
	$(DB_COMPOSE) exec -T postgres psql -v ON_ERROR_STOP=1 -U "$$POSTGRES_USER" -d "$(TEST_DB)" < db/ddl.sql && \
	$(DB_COMPOSE) exec -T postgres psql -v ON_ERROR_STOP=1 -U "$$POSTGRES_USER" -d "$(TEST_DB)" < db/seed/001_usuarios.sql && \
	TEST_DATABASE_URL="postgres://$$POSTGRES_USER:$$POSTGRES_PASSWORD@localhost:$${POSTGRES_PORT:-5432}/$(TEST_DB)?sslmode=disable" \
		go test -tags=integration -count=1 ./internal/adapters/secondary/postgres/; \
	status=$$?; $(DB_COMPOSE) exec -T postgres psql -U "$$POSTGRES_USER" -d postgres -c "DROP DATABASE IF EXISTS \"$(TEST_DB)\";" >/dev/null 2>&1; exit $$status

run-server:
	@go run . server --config .env
