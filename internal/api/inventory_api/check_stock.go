package inventoryapi

import (
	"context"

	"github.com/insukuro/marketplace_v2/internal/pb/inventory"
)

func (s *GRPCServer) CheckStock(ctx context.Context, request *inventory.CheckStockRequest) (*inventory.CheckStockResponse, error) {
	item, available, err := s.service.CheckAndReserve(
		ctx,
		request.GetOrderId(),
		request.GetItemId(),
		request.GetQuantity(),
	)
	if err != nil {
		return nil, err
	}

	return &inventory.CheckStockResponse{
		Available:         available,
		ItemId:            item.ID,
		RemainingQuantity: item.Quantity,
		Price:             item.Price,
	}, nil
}
