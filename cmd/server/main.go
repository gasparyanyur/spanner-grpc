package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"cloud.google.com/go/spanner"
	"google.golang.org/grpc"

	"test-task/internal/config"
	"test-task/internal/services"
	pbv1 "test-task/proto/product/v1"
)

func main() {
	cfg := config.Load()

	if cfg.SpannerEmulatorHost != "" {
		os.Setenv("SPANNER_EMULATOR_HOST", cfg.SpannerEmulatorHost)
	}

	ctx := context.Background()
	client, err := spanner.NewClient(ctx, cfg.SpannerDatabase)
	if err != nil {
		log.Fatalf("failed to create Spanner client: %v", err)
	}
	defer client.Close()

	opts := services.NewOptions(client)

	addr := ":" + cfg.GRPCPort
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	srv := grpc.NewServer()
	pbv1.RegisterProductServiceServer(srv, opts.ProductHandler)

	go func() {
		if err := srv.Serve(lis); err != nil {
			log.Fatalf("grpc serve: %v", err)
		}
	}()

	fmt.Printf("Product Catalog Service listening on %s\n", addr)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	srv.GracefulStop()
	fmt.Println("Server stopped")
}
