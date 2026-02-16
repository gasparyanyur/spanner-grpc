# Product Catalog Service

A simplified Product Catalog Service built with Go, following Domain-Driven Design, Clean Architecture, and CQRS patterns. Uses Google Cloud Spanner with the transactional outbox pattern for reliable event publishing.

## Architecture Overview

- **Domain Layer**: Pure business logic, no external dependencies. Uses `*big.Rat` for precise money calculations.
- **Application Layer**: Use cases (commands and queries) following the Golden Mutation Pattern.
- **Infrastructure**: Spanner repository, gRPC transport, transactional outbox for events.
- **CQRS**: Commands mutate via aggregates; queries use read models for optimization.

## Prerequisites

- Go 1.21+
- Docker (for Spanner emulator)
- Optional: `gcloud` CLI for running migrations

## Quick Start

### 1. Start Spanner Emulator

```bash
docker-compose up -d
```

This starts the Spanner emulator on ports 9010 and 9020.

### 2. Create Database and Run Migrations

```bash
# Run migrations via docker compose (no gcloud CLI needed)
make migrate

# Or use the setup script (requires gcloud CLI)
./scripts/setup_emulator.sh
```

### 3. Run Tests

```bash
# Env vars are set by Makefile from .env (copy .env.example to .env)
make test
# or: go test ./... -v
```

### 4. Start the gRPC Server

```bash
# Copy .env.example to .env, then:
make run
# or: go run ./cmd/server
```

The server listens on `:8080`.

### 5. Run the Client (Examples)

```bash
# With server running and .env (or GRPC_ADDR=localhost:8080)
make run-client
# or: go run ./cmd/client
```

The client demonstrates all API operations: create, activate, get, update, apply/remove discount, list, deactivate, archive.

## Project Structure

```
product-catalog-service/
├── cmd/
│   ├── server/main.go           # Service entry point
│   └── client/main.go           # Example gRPC client
├── internal/
│   ├── app/product/
│   │   ├── domain/              # Pure domain (product, discount, money, events)
│   │   ├── usecases/            # Command and query handlers
│   │   ├── queries/             # Query DTOs
│   │   ├── contracts/           # Repository interfaces
│   │   └── repo/                # Spanner implementation
│   ├── models/                  # DB model definitions
│   ├── transport/grpc/          # gRPC handlers
│   ├── services/                # DI container
│   └── pkg/committer, clock     # Shared utilities
├── proto/product/v1/            # gRPC API
├── migrations/                  # Spanner DDL
└── tests/e2e/                   # E2E tests
```

## API (gRPC)

| Method | Description |
|--------|-------------|
| CreateProduct | Create product with name, description, category, base price |
| UpdateProduct | Update product details |
| ActivateProduct | Activate a draft product |
| DeactivateProduct | Deactivate a product |
| ApplyDiscount | Apply percentage discount (start/end dates) |
| RemoveDiscount | Remove current discount |
| ArchiveProduct | Archive (soft delete) a product |
| GetProduct | Get product by ID with effective price |
| ListProducts | List active products with pagination and category filter |

## Design Decisions

- **Money as big.Rat**: Stored as numerator/denominator for exact decimal arithmetic (e.g. $19.99 = 1999/100). Avoids floating-point rounding errors.
- **Golden Mutation Pattern**: Every write follows: load aggregate → call domain → build plan → apply. Repositories return mutations; usecases apply them.
- **Transactional Outbox**: Domain events are persisted in the outbox table within the same transaction as the aggregate. A separate processor (not implemented) would publish to Pub/Sub.
- **Discount as INT64**: Percentage stored as integer (1–100) for simplicity. NUMERIC would work for fractional discounts.
- **Local CommitPlan**: The spec references `github.com/Vektor-AI/commitplan`. A local implementation in `pkg/committer` provides the same interface (plan + apply) using Spanner's `Apply()`.

## Testing

- **Unit tests**: Domain logic (money, discount, product, pricing calculator) in isolation.
- **E2E tests**: Full flow against Spanner emulator. Require emulator to be running and schema applied.

## Makefile Targets

- `make test` – Run all tests
- `make run` – Start the gRPC server
- `make proto` – Regenerate protobuf/gRPC code
- `make migrate` – Run migrations via docker compose

## Trade-offs

1. **No outbox processor**: Events are stored but not published. In production, a background job would poll the outbox and publish to Pub/Sub.
2. **Optimistic locking**: Not implemented. Concurrent updates could overwrite each other. Spanner's timestamps could be used for version checking.
3. **Read model consistency**: List queries read from the same tables as writes. For high throughput, a separate read replica or materialized view could be used.
