package product

import (
	"context"

	create_product "test-task/internal/app/product/usecases/create_product"
	update_product "test-task/internal/app/product/usecases/update_product"
	activate_product "test-task/internal/app/product/usecases/activate_product"
	deactivate_product "test-task/internal/app/product/usecases/deactivate_product"
	apply_discount "test-task/internal/app/product/usecases/apply_discount"
	remove_discount "test-task/internal/app/product/usecases/remove_discount"
	archive_product "test-task/internal/app/product/usecases/archive_product"
)

// createProductCmd wraps the create product usecase.
type createProductCmd struct {
	uc *create_product.Interactor
}

func (c *createProductCmd) Execute(ctx context.Context, req create_product.Request) (string, error) {
	return c.uc.Execute(ctx, req)
}

// NewCommands creates the Commands struct.
func NewCommands(
	create *create_product.Interactor,
	update *update_product.Interactor,
	activate *activate_product.Interactor,
	deactivate *deactivate_product.Interactor,
	applyDiscount *apply_discount.Interactor,
	removeDiscount *remove_discount.Interactor,
	archive *archive_product.Interactor,
) Commands {
	return Commands{
		CreateProduct:     &createProductCmd{uc: create},
		UpdateProduct:     &updateProductCmd{uc: update},
		ActivateProduct:   &activateProductCmd{uc: activate},
		DeactivateProduct: &deactivateProductCmd{uc: deactivate},
		ApplyDiscount:     &applyDiscountCmd{uc: applyDiscount},
		RemoveDiscount:    &removeDiscountCmd{uc: removeDiscount},
		ArchiveProduct:    &archiveProductCmd{uc: archive},
	}
}

// archiveProductCmd wraps the archive product usecase.
type archiveProductCmd struct {
	uc *archive_product.Interactor
}

func (c *archiveProductCmd) Execute(ctx context.Context, req archive_product.Request) error {
	return c.uc.Execute(ctx, req)
}

// updateProductCmd wraps the update product usecase.
type updateProductCmd struct {
	uc *update_product.Interactor
}

func (c *updateProductCmd) Execute(ctx context.Context, req update_product.Request) error {
	return c.uc.Execute(ctx, req)
}

// activateProductCmd wraps the activate product usecase.
type activateProductCmd struct {
	uc *activate_product.Interactor
}

func (c *activateProductCmd) Execute(ctx context.Context, req activate_product.Request) error {
	return c.uc.Execute(ctx, req)
}

// deactivateProductCmd wraps the deactivate product usecase.
type deactivateProductCmd struct {
	uc *deactivate_product.Interactor
}

func (c *deactivateProductCmd) Execute(ctx context.Context, req deactivate_product.Request) error {
	return c.uc.Execute(ctx, req)
}

// applyDiscountCmd wraps the apply discount usecase.
type applyDiscountCmd struct {
	uc *apply_discount.Interactor
}

func (c *applyDiscountCmd) Execute(ctx context.Context, req apply_discount.Request) error {
	return c.uc.Execute(ctx, req)
}

// removeDiscountCmd wraps the remove discount usecase.
type removeDiscountCmd struct {
	uc *remove_discount.Interactor
}

func (c *removeDiscountCmd) Execute(ctx context.Context, req remove_discount.Request) error {
	return c.uc.Execute(ctx, req)
}
