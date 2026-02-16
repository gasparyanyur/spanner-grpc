.PHONY: migrate test run run-client proto swagger

# Env vars: SPANNER_EMULATOR_HOST, SPANNER_DATABASE (full URI), GRPC_PORT, GRPC_ADDR
# Copy .env.example to .env and adjust, or set before make.

# Include .env if it exists
ifneq (,$(wildcard .env))
    include .env
    export
endif

# Defaults (used when not set in .env or environment)
SPANNER_PROJECT ?= test-project
SPANNER_INSTANCE ?= test-instance
SPANNER_DB_NAME ?= product-catalog
SPANNER_DATABASE ?= projects/$(SPANNER_PROJECT)/instances/$(SPANNER_INSTANCE)/databases/$(SPANNER_DB_NAME)
SPANNER_EMULATOR_HOST ?= localhost:9010
GRPC_PORT ?= 8080
GRPC_ADDR ?= localhost:$(GRPC_PORT)

export SPANNER_EMULATOR_HOST
export SPANNER_DATABASE
export GRPC_PORT
export GRPC_ADDR


migrate:
	@echo "Running migrations via docker compose..."
	@docker compose run --rm migrate
	@echo "Migrations complete."

test:
	go test ./... -v -count=1

run:
	go run ./cmd/server

run-client:
	go run ./cmd/client

proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		-I. proto/product/v1/product_service.proto

# Swagger docs - docs/swagger.yaml documents the Product Service API
swagger:
	@echo "Swagger spec: docs/swagger.yaml"
	@echo "View at: https://editor.swagger.io/ (paste docs/swagger.yaml)"
