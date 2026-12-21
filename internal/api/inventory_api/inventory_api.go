package inventoryapi

import (
	"context"

	"github.com/insukuro/marketplace_v2/internal/models"
	"github.com/insukuro/marketplace_v2/internal/pb/inventory"
)

type inventoryService interface {
	GetSales(ctx context.Context, itemID uint64) (models.Sales, error)
	UpsertItem(ctx context.Context, item models.Item) (uint64, error)
	GetItem(ctx context.Context, itemID uint64) (models.Item, error)
	CheckAndReserve(ctx context.Context, orderID, itemID uint64, quantity int32) (models.Item, bool, error)
	ListItems(ctx context.Context, limit, offset int32) ([]models.Item, int64, error)
}

type GRPCServer struct {
	inventory.UnimplementedInventoryServiceServer
	service inventoryService
}

func NewGRPCServer(service inventoryService) *GRPCServer {
	return &GRPCServer{service: service}
}
