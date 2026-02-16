package e2e

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"test-task/internal/app/product/contracts"
	"test-task/internal/app/product/domain"
	activate_product "test-task/internal/app/product/usecases/activate_product"
	apply_discount "test-task/internal/app/product/usecases/apply_discount"
	create_product "test-task/internal/app/product/usecases/create_product"
	deactivate_product "test-task/internal/app/product/usecases/deactivate_product"
	remove_discount "test-task/internal/app/product/usecases/remove_discount"
	update_product "test-task/internal/app/product/usecases/update_product"
	archive_product "test-task/internal/app/product/usecases/archive_product"
)

func TestProductCreationFlow(t *testing.T) {
	env := SetupTestEnv(t)
	ctx := context.Background()

	// Create product
	productID, err := env.CreateProduct.Execute(ctx, create_product.Request{
		Name:              "Test Product",
		Description:       "A test product",
		Category:          "electronics",
		BasePriceNum:      1999,
		BasePriceDenom:    100,
	})
	require.NoError(t, err)
	require.NotEmpty(t, productID)

	// Activate product (required for it to appear in active list)
	require.NoError(t, env.ActivateProduct.Execute(ctx, activate_product.Request{ProductID: productID}))

	// Verify: Query returns correct data
	product, err := env.GetProduct.Execute(ctx, productID)
	require.NoError(t, err)
	assert.Equal(t, "Test Product", product.Name)
	assert.Equal(t, "A test product", product.Description)
	assert.Equal(t, "electronics", product.Category)
	assert.Equal(t, int64(1999), product.BasePriceNum)
	assert.Equal(t, int64(100), product.BasePriceDenom)
	assert.Equal(t, int64(1999), product.EffectiveNum)
	assert.Equal(t, int64(100), product.EffectiveDenom)
	assert.Equal(t, "active", product.Status)

	// Verify: Outbox event was created
	events := getOutboxEvents(t, env.Client, productID)
	require.GreaterOrEqual(t, len(events), 1)
	eventTypes := make([]string, len(events))
	for i, e := range events {
		eventTypes[i] = e.EventType
	}
	assert.Contains(t, eventTypes, "product.created")
	assert.Contains(t, eventTypes, "product.activated")
}

func TestProductUpdateFlow(t *testing.T) {
	env := SetupTestEnv(t)
	ctx := context.Background()

	productID, err := env.CreateProduct.Execute(ctx, create_product.Request{
		Name:              "Original Name",
		Description:       "Original desc",
		Category:          "books",
		BasePriceNum:      999,
		BasePriceDenom:    100,
	})
	require.NoError(t, err)
	require.NoError(t, env.ActivateProduct.Execute(ctx, activate_product.Request{ProductID: productID}))

	err = env.UpdateProduct.Execute(ctx, update_product.Request{
		ProductID:   productID,
		Name:        "Updated Name",
		Description: "Updated description",
		Category:    "books",
	})
	require.NoError(t, err)

	product, err := env.GetProduct.Execute(ctx, productID)
	require.NoError(t, err)
	assert.Equal(t, "Updated Name", product.Name)
	assert.Equal(t, "Updated description", product.Description)

	events := getOutboxEvents(t, env.Client, productID)
	eventTypes := make([]string, len(events))
	for i, e := range events {
		eventTypes[i] = e.EventType
	}
	assert.Contains(t, eventTypes, "product.updated")
}

func TestDiscountApplicationFlow(t *testing.T) {
	env := SetupTestEnv(t)
	ctx := context.Background()

	productID, err := env.CreateProduct.Execute(ctx, create_product.Request{
		Name:              "Discounted Product",
		Description:       "20% off",
		Category:          "electronics",
		BasePriceNum:      10000, // $100.00
		BasePriceDenom:    100,
	})
	require.NoError(t, err)
	require.NoError(t, env.ActivateProduct.Execute(ctx, activate_product.Request{ProductID: productID}))

	now := time.Now()
	startDate := now.Add(-time.Hour)
	endDate := now.Add(24 * time.Hour)

	err = env.ApplyDiscount.Execute(ctx, apply_discount.Request{
		ProductID: productID,
		Percent:   20,
		StartDate: startDate,
		EndDate:   endDate,
	})
	require.NoError(t, err)

	product, err := env.GetProduct.Execute(ctx, productID)
	require.NoError(t, err)
	// 20% off $100 = $80 (may be 8000/100 or 80/1)
	effectivePrice := float64(product.EffectiveNum) / float64(product.EffectiveDenom)
	assert.InDelta(t, 80.0, effectivePrice, 0.001)
	require.NotNil(t, product.DiscountPct)
	assert.Equal(t, 20, *product.DiscountPct)

	events := getOutboxEvents(t, env.Client, productID)
	eventTypes := make([]string, len(events))
	for i, e := range events {
		eventTypes[i] = e.EventType
	}
	assert.Contains(t, eventTypes, "discount.applied")
}

func TestProductActivationDeactivation(t *testing.T) {
	env := SetupTestEnv(t)
	ctx := context.Background()

	productID, err := env.CreateProduct.Execute(ctx, create_product.Request{
		Name:              "Toggle Product",
		Description:       "",
		Category:          "misc",
		BasePriceNum:      500,
		BasePriceDenom:    100,
	})
	require.NoError(t, err)

	product, err := env.GetProduct.Execute(ctx, productID)
	require.NoError(t, err)
	require.NotNil(t, product)
	assert.Equal(t, "draft", product.Status)

	require.NoError(t, env.ActivateProduct.Execute(ctx, activate_product.Request{ProductID: productID}))
	product, err = env.GetProduct.Execute(ctx, productID)
	require.NoError(t, err)
	require.NotNil(t, product)
	assert.Equal(t, "active", product.Status)

	require.NoError(t, env.DeactivateProduct.Execute(ctx, deactivate_product.Request{ProductID: productID}))
	product, err = env.GetProduct.Execute(ctx, productID)
	require.NoError(t, err)
	require.NotNil(t, product)
	assert.Equal(t, "inactive", product.Status)
}

func TestBusinessRuleValidation(t *testing.T) {
	env := SetupTestEnv(t)
	ctx := context.Background()

	productID, err := env.CreateProduct.Execute(ctx, create_product.Request{
		Name:              "Inactive Product",
		Description:       "",
		Category:          "misc",
		BasePriceNum:      100,
		BasePriceDenom:    1,
	})
	require.NoError(t, err)
	// Do NOT activate

	now := time.Now()
	err = env.ApplyDiscount.Execute(ctx, apply_discount.Request{
		ProductID: productID,
		Percent:   10,
		StartDate: now.Add(-time.Hour),
		EndDate:   now.Add(time.Hour),
	})
	assert.ErrorIs(t, err, domain.ErrProductNotActive)
}

func TestListProductsWithPagination(t *testing.T) {
	env := SetupTestEnv(t)
	ctx := context.Background()

	// Create and activate a product
	productID, err := env.CreateProduct.Execute(ctx, create_product.Request{
		Name:              "List Test Product",
		Description:       "",
		Category:          "unique-category-list-test",
		BasePriceNum:      100,
		BasePriceDenom:    1,
	})
	require.NoError(t, err)
	require.NoError(t, env.ActivateProduct.Execute(ctx, activate_product.Request{ProductID: productID}))

	products, err := env.ListProducts.Execute(ctx, contracts.ListFilter{
		Category: strPtr("unique-category-list-test"),
		Status:   strPtr("active"),
		Limit:    10,
		Offset:   0,
	})
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(products), 1)
	found := false
	for _, p := range products {
		if p.ID == productID {
			found = true
			assert.Equal(t, "List Test Product", p.Name)
			break
		}
	}
	assert.True(t, found)
}

func TestArchiveProductFlow(t *testing.T) {
	env := SetupTestEnv(t)
	ctx := context.Background()

	productID, err := env.CreateProduct.Execute(ctx, create_product.Request{
		Name:              "To Archive",
		Description:       "",
		Category:          "misc",
		BasePriceNum:      100,
		BasePriceDenom:    1,
	})
	require.NoError(t, err)
	require.NoError(t, env.ActivateProduct.Execute(ctx, activate_product.Request{ProductID: productID}))

	require.NoError(t, env.ArchiveProduct.Execute(ctx, archive_product.Request{ProductID: productID}))

	product, err := env.GetProduct.Execute(ctx, productID)
	require.NoError(t, err)
	assert.Equal(t, "archived", product.Status)

	events := getOutboxEvents(t, env.Client, productID)
	eventTypes := make([]string, len(events))
	for i, e := range events {
		eventTypes[i] = e.EventType
	}
	assert.Contains(t, eventTypes, "product.archived")
}

func TestRemoveDiscountFlow(t *testing.T) {
	env := SetupTestEnv(t)
	ctx := context.Background()

	productID, err := env.CreateProduct.Execute(ctx, create_product.Request{
		Name:              "Discount Then Remove",
		Description:       "",
		Category:          "electronics",
		BasePriceNum:      10000,
		BasePriceDenom:    100,
	})
	require.NoError(t, err)
	require.NoError(t, env.ActivateProduct.Execute(ctx, activate_product.Request{ProductID: productID}))

	now := time.Now()
	require.NoError(t, env.ApplyDiscount.Execute(ctx, apply_discount.Request{
		ProductID: productID,
		Percent:   15,
		StartDate: now.Add(-time.Hour),
		EndDate:   now.Add(time.Hour),
	}))

	product, _ := env.GetProduct.Execute(ctx, productID)
	require.NotNil(t, product.DiscountPct)
	assert.Equal(t, 15, *product.DiscountPct)

	require.NoError(t, env.RemoveDiscount.Execute(ctx, remove_discount.Request{ProductID: productID}))

	product, _ = env.GetProduct.Execute(ctx, productID)
	assert.Nil(t, product.DiscountPct)
	effectivePrice := float64(product.EffectiveNum) / float64(product.EffectiveDenom)
	assert.InDelta(t, 100.0, effectivePrice, 0.001)

	events := getOutboxEvents(t, env.Client, productID)
	eventTypes := make([]string, len(events))
	for i, e := range events {
		eventTypes[i] = e.EventType
	}
	assert.Contains(t, eventTypes, "discount.removed")
}

func strPtr(s string) *string {
	return &s
}
