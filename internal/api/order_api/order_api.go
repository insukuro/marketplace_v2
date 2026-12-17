package orderapi

import (
	"context"

	"github.com/insukuro/marketplace_v2/internal/models"
	"github.com/insukuro/marketplace_v2/internal/pb/orders"
)

type orderService interface {
	Create(ctx context.Context, userID, itemID uint64, quantity int32) (models.Order, error)
	Get(ctx context.Context, orderID uint64) (models.Order, error)
}

type GRPCServer struct {
	orders.UnimplementedOrderServiceServer
	service orderService
}

func NewGRPCServer(service orderService) *GRPCServer {
	return &GRPCServer{service: service}
}
