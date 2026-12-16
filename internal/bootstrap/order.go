package bootstrap

import (
	"context"
	"fmt"

	"github.com/insukuro/marketplace_v2/config"
	"github.com/insukuro/marketplace_v2/internal/api/order_api"
	"github.com/insukuro/marketplace_v2/internal/clients/inventory_client"
	"github.com/insukuro/marketplace_v2/internal/pb/inventory"
	"github.com/insukuro/marketplace_v2/internal/pb/orders"
	"github.com/insukuro/marketplace_v2/internal/producer/order_producer"
	"github.com/insukuro/marketplace_v2/internal/services/order_service"
	"github.com/insukuro/marketplace_v2/internal/storage/pgstorage"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func RunOrder(cfg *config.Config) error {
	settings := cfg.OrderServiceSettings
	pool, err := openDatabase(cfg.Database)
	if err != nil {
		return err
	}
	defer pool.Close()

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

	broker := fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)
	publisher := orderproducer.NewKafkaPublisher([]string{broker}, cfg.Kafka.OrderCreatedTopic)
	defer publisher.Close()

	service := orderservice.NewService(storage, client, publisher)
	server := grpc.NewServer()
	orders.RegisterOrderServiceServer(server, orderapi.NewGRPCServer(service))

	return serve(context.Background(), server, settings.GRPCAddr, settings.HTTPAddr,
		"internal/pb/swagger/orders/orders.swagger.json",
		orders.RegisterOrderServiceHandlerFromEndpoint)
}
