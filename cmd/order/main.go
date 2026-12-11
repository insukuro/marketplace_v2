package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/insukuro/marketplace_v2/config"
	"github.com/insukuro/marketplace_v2/internal/order"
	inventorypb "github.com/insukuro/marketplace_v2/internal/pb/inventory"
	orderspb "github.com/insukuro/marketplace_v2/internal/pb/orders"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		log.Fatal(err)
	}

	connectionString := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s",
		cfg.Database.Username,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.DBName,
	)

	orderStorage, err := order.NewStorage(connectionString)
	if err != nil {
		log.Fatal(err)
	}

	inventoryConnection, err := grpc.Dial(
		cfg.OrderServiceSettings.InventoryGRPCAddr,
		grpc.WithInsecure(),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer inventoryConnection.Close()

	inventoryClient := order.NewInventoryClient(
		inventorypb.NewInventoryServiceClient(inventoryConnection),
	)
	brokers := []string{fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)}
	publisher := order.NewKafkaPublisher(brokers, cfg.Kafka.StudentInfoEventTopicName)
	service := order.NewService(orderStorage, inventoryClient, publisher)

	go runGRPC(cfg.OrderServiceSettings.GRPCAddr, order.NewGRPCServer(service))
	runGateway(cfg.OrderServiceSettings.HTTPAddr, cfg.OrderServiceSettings.GRPCAddr)
}

// runGRPC запускает Order gRPC-сервис.
func runGRPC(address string, server *order.GRPCServer) {
	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()
	orderspb.RegisterOrderServiceServer(grpcServer, server)
	log.Printf("Order gRPC listening on %s", address)
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatal(err)
	}
}

// runGateway использует штатный gRPC-Gateway для HTTP-маршрутов OrderService.
func runGateway(address string, grpcAddress string) {
	mux := http.NewServeMux()

	mux.HandleFunc("/swagger.json", func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		http.ServeFile(writer, request, "internal/pb/swagger/orders/orders.swagger.json")
	})
	mux.Handle("/docs/", httpSwagger.Handler(
		httpSwagger.URL("/swagger.json"),
	))

	gatewayMux := runtime.NewServeMux()
	options := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}
	if err := orderspb.RegisterOrderServiceHandlerFromEndpoint(
		context.Background(),
		gatewayMux,
		grpcAddress,
		options,
	); err != nil {
		log.Fatal(err)
	}
	mux.Handle("/", gatewayMux)

	log.Printf("Order HTTP gateway listening on %s", address)
	log.Fatal(http.ListenAndServe(address, mux))
}
