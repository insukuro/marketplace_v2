package bootstrap

import (
	"context"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"

	"github.com/insukuro/marketplace_v2/config"
	inventoryapi "github.com/insukuro/marketplace_v2/internal/api/inventory_api"
	"github.com/insukuro/marketplace_v2/internal/cache"
	orderconsumer "github.com/insukuro/marketplace_v2/internal/consumer/order_consumer"
	"github.com/insukuro/marketplace_v2/internal/pb/inventory"
	"github.com/insukuro/marketplace_v2/internal/pb/swagger"
	inventoryservice "github.com/insukuro/marketplace_v2/internal/services/inventory_service"
	"github.com/insukuro/marketplace_v2/internal/storage/pgstorage"
)

func RunInventory(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) error {
	settings := cfg.InventoryServiceSettings
	storage, err := pgstorage.NewInventoryStorage(pool)
	if err != nil {
		return err
	}

	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "127.0.0.1:6379"
	}
	items := cache.NewItems(addr)
	defer items.Close()
	service := inventoryservice.NewServiceWithCache(storage, items)
	server := grpc.NewServer(grpc.UnaryInterceptor(handleError))
	inventory.RegisterInventoryServiceServer(server, inventoryapi.NewGRPCServer(service))

	ctx, stop := context.WithCancel(ctx)
	done := make(chan struct{})
	componentErr := make(chan error, 1)
	go func() {
		defer close(done)
		if err := orderconsumer.Run(ctx, cfg.Kafka.Address(), cfg.Kafka.OrderCreatedTopic, storage); err != nil {
			componentErr <- err
		}
	}()
	defer func() {
		stop()
		<-done
	}()

	return serve(ctx, server, settings.GRPCAddr, settings.GatewayAddr, swagger.Inventory, inventory.RegisterInventoryServiceHandlerFromEndpoint, componentErr)
}
