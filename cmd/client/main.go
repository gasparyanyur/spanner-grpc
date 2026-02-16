package main

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	"test-task/internal/config"
	pbv1 "test-task/proto/product/v1"
)

func main() {
	cfg := config.Load()

	conn, err := grpc.NewClient(cfg.GRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	client := pbv1.NewProductServiceClient(conn)
	ctx := context.Background()

	fmt.Println("=== Product Catalog Client Examples ===")

	// Example 1: Create product
	productID, err := exampleCreateProduct(ctx, client)
	if err != nil {
		log.Fatalf("%s\n\nHint: Ensure the server is running (make run or go run ./cmd/server)", formatErr(err, cfg.GRPCAddr))
	}
	fmt.Printf("Created product: %s\n\n", productID)

	// Example 2: Activate product
	if err := exampleActivateProduct(ctx, client, productID); err != nil {
		log.Fatalf("activate product: %v", err)
	}
	fmt.Println("Product activated")

	// Example 3: Get product
	if err := exampleGetProduct(ctx, client, productID); err != nil {
		log.Fatalf("get product: %v", err)
	}

	// Example 4: Update product
	if err := exampleUpdateProduct(ctx, client, productID); err != nil {
		log.Fatalf("update product: %v", err)
	}
	fmt.Println("Product updated")

	// Example 5: Apply discount
	if err := exampleApplyDiscount(ctx, client, productID); err != nil {
		log.Fatalf("apply discount: %v", err)
	}
	fmt.Println("Discount applied (20% off)")

	// Example 6: Get product (with discount)
	if err := exampleGetProduct(ctx, client, productID); err != nil {
		log.Fatalf("get product: %v", err)
	}

	// Example 7: List products
	if err := exampleListProducts(ctx, client); err != nil {
		log.Fatalf("list products: %v", err)
	}

	// Example 8: Remove discount
	if err := exampleRemoveDiscount(ctx, client, productID); err != nil {
		log.Fatalf("remove discount: %v", err)
	}
	fmt.Println("Discount removed")

	// Example 9: Deactivate product
	if err := exampleDeactivateProduct(ctx, client, productID); err != nil {
		log.Fatalf("deactivate product: %v", err)
	}
	fmt.Println("Product deactivated")

	fmt.Println("=== All examples completed ===")
}

func exampleCreateProduct(ctx context.Context, client pbv1.ProductServiceClient) (string, error) {
	resp, err := client.CreateProduct(ctx, &pbv1.CreateProductRequest{
		Name:                 "Example Widget",
		Description:          "A sample product for client demo",
		Category:             "electronics",
		BasePriceNumerator:   1999, // $19.99
		BasePriceDenominator: 100,
	})
	if err != nil {
		return "", err
	}
	return resp.ProductId, nil
}

func exampleActivateProduct(ctx context.Context, client pbv1.ProductServiceClient, productID string) error {
	_, err := client.ActivateProduct(ctx, &pbv1.ActivateProductRequest{ProductId: productID})
	return err
}

func exampleGetProduct(ctx context.Context, client pbv1.ProductServiceClient, productID string) error {
	resp, err := client.GetProduct(ctx, &pbv1.GetProductRequest{ProductId: productID})
	if err != nil {
		return err
	}
	effectivePrice := float64(resp.EffectivePriceNumerator) / float64(resp.EffectivePriceDenominator)
	fmt.Printf("GetProduct: %s | %s | $%.2f | status=%s\n",
		resp.ProductId, resp.Name, effectivePrice, resp.Status)
	if resp.DiscountPercent != nil {
		fmt.Printf("  └─ discount: %d%% (%s - %s)\n",
			*resp.DiscountPercent, resp.GetDiscountStartDate(), resp.GetDiscountEndDate())
	}
	fmt.Println()
	return nil
}

func exampleUpdateProduct(ctx context.Context, client pbv1.ProductServiceClient, productID string) error {
	_, err := client.UpdateProduct(ctx, &pbv1.UpdateProductRequest{
		ProductId:   productID,
		Name:        "Example Widget (Updated)",
		Description: "Updated description for client demo",
		Category:    "electronics",
	})
	return err
}

func exampleApplyDiscount(ctx context.Context, client pbv1.ProductServiceClient, productID string) error {
	now := time.Now()
	_, err := client.ApplyDiscount(ctx, &pbv1.ApplyDiscountRequest{
		ProductId: productID,
		Percent:   20,
		StartDate: now.Add(-time.Hour).Format(time.RFC3339),
		EndDate:   now.Add(24 * time.Hour).Format(time.RFC3339),
	})
	return err
}

func exampleListProducts(ctx context.Context, client pbv1.ProductServiceClient) error {
	resp, err := client.ListProducts(ctx, &pbv1.ListProductsRequest{
		Category: strPtr("electronics"),
		Status:   strPtr("active"),
		Limit:    10,
		Offset:   0,
	})
	if err != nil {
		return err
	}
	fmt.Printf("ListProducts: %d product(s)\n", len(resp.Products))
	for _, p := range resp.Products {
		price := float64(p.EffectivePriceNumerator) / float64(p.EffectivePriceDenominator)
		fmt.Printf("  - %s | %s | $%.2f\n", p.ProductId, p.Name, price)
	}
	fmt.Println()
	return nil
}

func exampleRemoveDiscount(ctx context.Context, client pbv1.ProductServiceClient, productID string) error {
	_, err := client.RemoveDiscount(ctx, &pbv1.RemoveDiscountRequest{ProductId: productID})
	return err
}

func exampleDeactivateProduct(ctx context.Context, client pbv1.ProductServiceClient, productID string) error {
	_, err := client.DeactivateProduct(ctx, &pbv1.DeactivateProductRequest{ProductId: productID})
	return err
}

func strPtr(s string) *string {
	return &s
}

func formatErr(err error, addr string) string {
	if err == nil {
		return ""
	}
	if s, ok := status.FromError(err); ok && s.Code() == codes.Unavailable {
		if strings.Contains(err.Error(), "connection refused") {
			return fmt.Sprintf("Connection refused: server not running at %s", addr)
		}
	}
	return err.Error()
}
