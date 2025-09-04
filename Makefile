BACKEND_DIR=backend
MIGRATIONS_DIR=internal/db/sql/migrations
DB_URL=postgres://postgres:postgres@localhost:5432/bball?sslmode=disable


## BACKEND
run-backend:
	cd $(BACKEND_DIR) && go run cmd/api/main.go

test-backend:
	cd $(BACKEND_DIR) && go test ./...

create-migration:
	@if [ -z "$(name)" ]; then \
		echo "Usage: make create-migration name=your_migration_name"; \
		exit 1; \
	fi
	cd $(BACKEND_DIR) && migrate create -ext sql -dir $(MIGRATIONS_DIR) -seq $(name)

up-migrations:
	cd $(BACKEND_DIR) && migrate -path $(MIGRATIONS_DIR) -database "$(DB_URL)" up

down-migration:
	cd $(BACKEND_DIR) && migrate -path $(MIGRATIONS_DIR) -database "$(DB_URL)" down 1

sqlc-generate:
	cd $(BACKEND_DIR) && sqlc generate

## FRONTEND