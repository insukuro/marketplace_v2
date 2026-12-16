package bootstrap

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/insukuro/marketplace_v2/config"
	"github.com/insukuro/marketplace_v2/internal/api/inventory_api"
	"github.com/insukuro/marketplace_v2/internal/consumer/order_consumer"
	"github.com/insukuro/marketplace_v2/internal/pb/inventory"
	"github.com/insukuro/marketplace_v2/internal/services/inventory_service"
	"github.com/insukuro/marketplace_v2/internal/storage/pgstorage"
	"google.golang.org/grpc"
)

func RunInventory(cfg *config.Config) error {
	settings := cfg.InventoryServiceSettings
	pool, err := openDatabase(cfg.Database)
	if err != nil {
		return err
	}
	defer pool.Close()

	storage, err := pgstorage.NewInventoryStorage(pool)
	if err != nil {
		return err
	}

	service := inventoryservice.NewService(storage)
	server := grpc.NewServer()
	inventory.RegisterInventoryServiceServer(server, inventoryapi.NewGRPCServer(service))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	broker := fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)
	done := make(chan struct{})
	go func() {
		defer close(done)
		orderconsumer.Run(ctx, broker, cfg.Kafka.OrderCreatedTopic, storage)
	}()
	defer func() {
		stop()
		<-done
	}()

	return serve(ctx, server, settings.GRPCAddr, settings.HTTPAddr,
		"internal/pb/swagger/inventory/inventory.swagger.json",
		inventory.RegisterInventoryServiceHandlerFromEndpoint)
}
