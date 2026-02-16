package product

import (
	pbv1 "test-task/proto/product/v1"
)

// Handler implements the gRPC ProductService server.
// See docs/swagger.yaml for OpenAPI documentation of the API.
type Handler struct {
	pbv1.UnimplementedProductServiceServer
	commands Commands
	queries  Queries
}

// Commands holds all command usecases.
type Commands struct {
	CreateProduct     *createProductCmd
	UpdateProduct     *updateProductCmd
	ActivateProduct   *activateProductCmd
	DeactivateProduct *deactivateProductCmd
	ApplyDiscount     *applyDiscountCmd
	RemoveDiscount    *removeDiscountCmd
	ArchiveProduct    *archiveProductCmd
}

// Queries holds all query usecases.
type Queries struct {
	GetProduct  *getProductQuery
	ListProducts *listProductsQuery
}

// NewHandler creates a new product gRPC handler.
func NewHandler(commands Commands, queries Queries) *Handler {
	return &Handler{
		commands: commands,
		queries:  queries,
	}
}
