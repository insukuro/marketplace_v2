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
	"github.com/Domenick1991/marketplace_v2/internal/inventory"
	inventorypb "github.com/Domenick1991/marketplace_v2/internal/pb/inventory"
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

// runGateway принимает HTTP-запросы и вызывает InventoryService через gRPC.
func runGateway(address string, grpcAddress string) {
	connection, err := grpc.Dial(grpcAddress, grpc.WithInsecure())
	if err != nil {
		log.Fatal(err)
	}
	defer connection.Close()

	client := inventorypb.NewInventoryServiceClient(connection)
	mux := http.NewServeMux()

	mux.HandleFunc("/swagger.json", func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		content, err := os.ReadFile("internal/pb/swagger/inventory.swagger.json")
		if err != nil {
			http.Error(writer, err.Error(), http.StatusNotFound)
			return
		}
		writer.Write(content)
	})

	mux.HandleFunc("/inventory/items", func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost {
			http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var requestBody inventorypb.UpsertItemRequest
		if err := json.NewDecoder(request.Body).Decode(&requestBody); err != nil {
			http.Error(writer, err.Error(), http.StatusBadRequest)
			return
		}

		response, err := client.UpsertItem(context.Background(), &requestBody)
		if err != nil {
			http.Error(writer, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(writer, http.StatusOK, response)
	})

	mux.HandleFunc("/inventory/items/", func(writer http.ResponseWriter, request *http.Request) {
		itemID, err := strconv.ParseUint(request.URL.Path[len("/inventory/items/"):], 10, 64)
		if err != nil {
			http.Error(writer, "некорректный item_id", http.StatusBadRequest)
			return
		}

		response, err := client.GetItem(context.Background(), &inventorypb.GetItemRequest{ItemId: itemID})
		if err != nil {
			http.Error(writer, err.Error(), http.StatusNotFound)
			return
		}
		writeJSON(writer, http.StatusOK, response)
	})

	mux.HandleFunc("/inventory/check", func(writer http.ResponseWriter, request *http.Request) {
		var requestBody inventorypb.CheckStockRequest
		if err := json.NewDecoder(request.Body).Decode(&requestBody); err != nil {
			http.Error(writer, err.Error(), http.StatusBadRequest)
			return
		}

		response, err := client.CheckStock(context.Background(), &requestBody)
		if err != nil {
			http.Error(writer, err.Error(), http.StatusConflict)
			return
		}
		writeJSON(writer, http.StatusOK, response)
	})

	log.Printf("Inventory HTTP gateway listening on %s", address)
	log.Fatal(http.ListenAndServe(address, mux))
}

func writeJSON(writer http.ResponseWriter, status int, value interface{}) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	if err := json.NewEncoder(writer).Encode(value); err != nil {
		log.Printf("ошибка записи HTTP ответа: %v", err)
	}
}
