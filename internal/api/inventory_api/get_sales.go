package inventoryapi

import (
	"context"

	"github.com/insukuro/marketplace_v2/internal/pb/inventory"
)

func (s *GRPCServer) GetSales(ctx context.Context, request *inventory.GetItemRequest) (*inventory.GetSalesResponse, error) {
	sales, err := s.service.GetSales(ctx, request.GetItemId())
	if err != nil {
		return nil, err
	}
	return &inventory.GetSalesResponse{
		Orders:   sales.Orders,
		Quantity: sales.Quantity,
		Revenue:  sales.Revenue,
	}, nil
}
