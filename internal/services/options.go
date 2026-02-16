package services

import (
	"cloud.google.com/go/spanner"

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
	"test-task/internal/transport/grpc/product"
)

// Options holds all dependencies for the application.
type Options struct {
	SpannerClient *spanner.Client
	ProductHandler *product.Handler
}

// NewOptions wires up the DI container.
func NewOptions(client *spanner.Client) *Options {
	cl := clock.SystemClock{}
	comm := committer.NewSpannerCommitter(client)
	productRepo := repo.NewProductRepo(client)
	outboxRepo := repo.NewOutboxRepo()
	readModel := repo.NewProductReadModel(client)

	createUC := create_product.NewInteractor(productRepo, outboxRepo, comm, cl)
	updateUC := update_product.NewInteractor(productRepo, outboxRepo, comm, cl)
	activateUC := activate_product.NewInteractor(productRepo, outboxRepo, comm, cl)
	deactivateUC := deactivate_product.NewInteractor(productRepo, outboxRepo, comm, cl)
	applyDiscountUC := apply_discount.NewInteractor(productRepo, outboxRepo, comm, cl)
	removeDiscountUC := remove_discount.NewInteractor(productRepo, outboxRepo, comm, cl)
	archiveUC := archive_product.NewInteractor(productRepo, outboxRepo, comm, cl)

	getQuery := get_product.NewQuery(readModel)
	listQuery := list_products.NewQuery(readModel)

	commands := product.NewCommands(createUC, updateUC, activateUC, deactivateUC, applyDiscountUC, removeDiscountUC, archiveUC)
	queries := product.NewQueries(getQuery, listQuery)
	handler := product.NewHandler(commands, queries)

	return &Options{
		SpannerClient:  client,
		ProductHandler: handler,
	}
}
