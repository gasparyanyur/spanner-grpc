package e2e

import (
	"context"
	"os"
	"testing"

	"cloud.google.com/go/spanner"
	"google.golang.org/api/iterator"

	create_product "test-task/internal/app/product/usecases/create_product"
	update_product "test-task/internal/app/product/usecases/update_product"
	activate_product "test-task/internal/app/product/usecases/activate_product"
	deactivate_product "test-task/internal/app/product/usecases/deactivate_product"
	apply_discount "test-task/internal/app/product/usecases/apply_discount"
	remove_discount "test-task/internal/app/product/usecases/remove_discount"
	archive_product "test-task/internal/app/product/usecases/archive_product"
	get_product "test-task/internal/app/product/queries/get_product"
	list_products "test-task/internal/app/product/queries/list_products"
	"test-task/internal/app/product/repo"
	"test-task/internal/pkg/clock"
	"test-task/internal/pkg/committer"
)

// TestEnv holds the test environment with real Spanner (emulator), repos, usecases.
type TestEnv struct {
	Client         *spanner.Client
	CreateProduct  *create_product.Interactor
	UpdateProduct  *update_product.Interactor
	ActivateProduct *activate_product.Interactor
	DeactivateProduct *deactivate_product.Interactor
	ApplyDiscount   *apply_discount.Interactor
	RemoveDiscount  *remove_discount.Interactor
	ArchiveProduct  *archive_product.Interactor
	GetProduct      *get_product.Query
	ListProducts   *list_products.Query
}

// SetupTestEnv creates a test environment connected to Spanner emulator.
// Requires: SPANNER_EMULATOR_HOST=localhost:9010 and database to exist with schema.
func SetupTestEnv(t *testing.T) *TestEnv {
	t.Helper()

	// Use emulator - must be set before creating client
	if os.Getenv("SPANNER_EMULATOR_HOST") == "" {
		os.Setenv("SPANNER_EMULATOR_HOST", "localhost:9010")
	}

	db := os.Getenv("SPANNER_DATABASE")
	if db == "" {
		db = "projects/test-project/instances/test-instance/databases/product-catalog"
	}

	ctx := context.Background()
	client, err := spanner.NewClient(ctx, db)
	if err != nil {
		t.Skipf("Skipping E2E: cannot connect to Spanner emulator: %v. Start with: docker-compose up -d", err)
	}

	cl := clock.SystemClock{}
	comm := committer.NewSpannerCommitter(client)
	productRepo := repo.NewProductRepo(client)
	outboxRepo := repo.NewOutboxRepo()
	readModel := repo.NewProductReadModel(client)

	return &TestEnv{
		Client:          client,
		CreateProduct:   create_product.NewInteractor(productRepo, outboxRepo, comm, cl),
		UpdateProduct:   update_product.NewInteractor(productRepo, outboxRepo, comm, cl),
		ActivateProduct: activate_product.NewInteractor(productRepo, outboxRepo, comm, cl),
		DeactivateProduct: deactivate_product.NewInteractor(productRepo, outboxRepo, comm, cl),
		ApplyDiscount:   apply_discount.NewInteractor(productRepo, outboxRepo, comm, cl),
		RemoveDiscount:  remove_discount.NewInteractor(productRepo, outboxRepo, comm, cl),
		ArchiveProduct:  archive_product.NewInteractor(productRepo, outboxRepo, comm, cl),
		GetProduct:      get_product.NewQuery(readModel),
		ListProducts:   list_products.NewQuery(readModel),
	}
}

// getOutboxEvents fetches outbox events for an aggregate (for verification).
func getOutboxEvents(t *testing.T, client *spanner.Client, aggregateID string) []outboxRow {
	t.Helper()
	ctx := context.Background()

	stmt := spanner.Statement{
		SQL:    `SELECT event_id, event_type, aggregate_id, status FROM outbox_events WHERE aggregate_id = @aid ORDER BY created_at`,
		Params: map[string]interface{}{"aid": aggregateID},
	}

	iter := client.Single().Query(ctx, stmt)
	defer iter.Stop()

	var rows []outboxRow
	for {
		row, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			t.Fatalf("query outbox: %v", err)
		}

		var r outboxRow
		if err := row.ToStruct(&r); err != nil {
			t.Fatalf("scan outbox row: %v", err)
		}
		rows = append(rows, r)
	}
	return rows
}

type outboxRow struct {
	EventID     string `spanner:"event_id"`
	EventType   string `spanner:"event_type"`
	AggregateID string `spanner:"aggregate_id"`
	Status      string `spanner:"status"`
}

// CleanProducts deletes all products (and outbox) for test isolation.
// Use with care - only in tests.
func (e *TestEnv) CleanProducts(t *testing.T) {
	t.Helper()
	ctx := context.Background()

	// Delete from outbox first (FK if any), then products
	_, err := e.Client.Apply(ctx, []*spanner.Mutation{
		spanner.Delete("outbox_events", spanner.AllKeys()),
		spanner.Delete("products", spanner.AllKeys()),
	})
	if err != nil {
		t.Logf("cleanup warning: %v", err)
	}
}
