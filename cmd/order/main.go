package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"

	"github.com/Domenick1991/marketplace_v2/config"
	"github.com/Domenick1991/marketplace_v2/internal/order"
	inventorypb "github.com/Domenick1991/marketplace_v2/internal/pb/inventory"
	orderspb "github.com/Domenick1991/marketplace_v2/internal/pb/orders"
	"google.golang.org/grpc"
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

// runGateway принимает HTTP-запросы и вызывает OrderService через gRPC.
func runGateway(address string, grpcAddress string) {
	connection, err := grpc.Dial(grpcAddress, grpc.WithInsecure())
	if err != nil {
		log.Fatal(err)
	}
	defer connection.Close()

	client := orderspb.NewOrderServiceClient(connection)
	mux := http.NewServeMux()

	mux.HandleFunc("/swagger.json", func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		content, err := os.ReadFile("internal/pb/swagger/orders.swagger.json")
		if err != nil {
			http.Error(writer, err.Error(), http.StatusNotFound)
			return
		}
		writer.Write(content)
	})

	mux.HandleFunc("/orders", func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost {
			http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var requestBody orderspb.CreateOrderRequest
		if err := json.NewDecoder(request.Body).Decode(&requestBody); err != nil {
			http.Error(writer, err.Error(), http.StatusBadRequest)
			return
		}

		response, err := client.CreateOrder(context.Background(), &requestBody)
		if err != nil {
			http.Error(writer, err.Error(), http.StatusConflict)
			return
		}
		writeJSON(writer, http.StatusOK, response)
	})

	mux.HandleFunc("/orders/", func(writer http.ResponseWriter, request *http.Request) {
		orderID, err := strconv.ParseUint(request.URL.Path[len("/orders/"):], 10, 64)
		if err != nil {
			http.Error(writer, "некорректный order_id", http.StatusBadRequest)
			return
		}

		response, err := client.GetOrder(context.Background(), &orderspb.GetOrderRequest{OrderId: orderID})
		if err != nil {
			http.Error(writer, err.Error(), http.StatusNotFound)
			return
		}
		writeJSON(writer, http.StatusOK, response)
	})

	log.Printf("Order HTTP gateway listening on %s", address)
	log.Fatal(http.ListenAndServe(address, mux))
}

func writeJSON(writer http.ResponseWriter, status int, value interface{}) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	if err := json.NewEncoder(writer).Encode(value); err != nil {
		log.Printf("ошибка записи HTTP ответа: %v", err)
	}
}
