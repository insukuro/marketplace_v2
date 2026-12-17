package bootstrap

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/insukuro/marketplace_v2/config"
	orderapi "github.com/insukuro/marketplace_v2/internal/api/order_api"
	inventoryclient "github.com/insukuro/marketplace_v2/internal/clients/inventory_client"
	"github.com/insukuro/marketplace_v2/internal/pb/inventory"
	"github.com/insukuro/marketplace_v2/internal/pb/orders"
	"github.com/insukuro/marketplace_v2/internal/pb/swagger"
	orderproducer "github.com/insukuro/marketplace_v2/internal/producer/order_producer"
	orderservice "github.com/insukuro/marketplace_v2/internal/services/order_service"
	"github.com/insukuro/marketplace_v2/internal/storage/pgstorage"
)

func RunOrder(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) error {
	settings := cfg.OrderServiceSettings
	storage, err := pgstorage.NewOrderStorage(pool)
	if err != nil {
		return err
	}

	connection, err := grpc.NewClient(settings.InventoryGRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer connection.Close()
	client := inventoryclient.NewInventoryClient(inventory.NewInventoryServiceClient(connection))

	publisher := orderproducer.NewKafkaPublisher([]string{cfg.Kafka.Address()}, cfg.Kafka.OrderCreatedTopic)
	defer publisher.Close()

	service := orderservice.NewService(storage, client, publisher)
	server := grpc.NewServer(grpc.UnaryInterceptor(handleError))
	orders.RegisterOrderServiceServer(server, orderapi.NewGRPCServer(service))

	return serve(ctx, server, settings.GRPCAddr, settings.HTTPAddr, swagger.Orders, orders.RegisterOrderServiceHandlerFromEndpoint)
}
