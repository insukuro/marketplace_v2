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
	"github.com/insukuro/marketplace_v2/internal/inventory"
	inventorypb "github.com/insukuro/marketplace_v2/internal/pb/inventory"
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

	storage, err := inventory.NewStorage(connectionString)
	if err != nil {
		log.Fatal(err)
	}
	service := inventory.NewService(storage)
	server := inventory.NewGRPCServer(service)

	go runGRPC(cfg.InventoryServiceSettings.GRPCAddr, server)
	runGateway(cfg.InventoryServiceSettings.HTTPAddr, cfg.InventoryServiceSettings.GRPCAddr)
}

// runGRPC запускает Inventory gRPC-сервис.
func runGRPC(address string, server *inventory.GRPCServer) {
	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()
	inventorypb.RegisterInventoryServiceServer(grpcServer, server)
	log.Printf("Inventory gRPC listening on %s", address)
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatal(err)
	}
}

// runGateway использует штатный gRPC-Gateway для HTTP-маршрутов InventoryService.
func runGateway(address string, grpcAddress string) {
	mux := http.NewServeMux()

	mux.HandleFunc("/swagger.json", func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		http.ServeFile(writer, request, "internal/pb/swagger/inventory/inventory.swagger.json")
	})
	mux.Handle("/docs/", httpSwagger.Handler(
		httpSwagger.URL("/swagger.json"),
	))

	gatewayMux := runtime.NewServeMux()
	options := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}
	if err := inventorypb.RegisterInventoryServiceHandlerFromEndpoint(
		context.Background(),
		gatewayMux,
		grpcAddress,
		options,
	); err != nil {
		log.Fatal(err)
	}
	mux.Handle("/", gatewayMux)

	log.Printf("Inventory HTTP gateway listening on %s", address)
	log.Fatal(http.ListenAndServe(address, mux))
}
