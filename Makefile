.PHONY: db-up db-down db-migrate db-reset run tidy

db-up:
	docker compose up -d

db-down:
	docker compose down

# Requires golang-migrate: go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
db-migrate:
	migrate -path migrations -database "$${DATABASE_URL}" up

db-reset: db-down db-up
	@sleep 3
	$(MAKE) db-migrate

run:
	go run ./cmd/api

tidy:
	go mod tidy
