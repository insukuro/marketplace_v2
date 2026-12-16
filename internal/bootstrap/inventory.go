package bootstrap

import (
	"github.com/insukuro/marketplace_v2/config"
	"github.com/insukuro/marketplace_v2/internal/api/inventory_api"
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

	return serve(server, settings.GRPCAddr, settings.HTTPAddr,
		"internal/pb/swagger/inventory/inventory.swagger.json",
		inventory.RegisterInventoryServiceHandlerFromEndpoint)
}
