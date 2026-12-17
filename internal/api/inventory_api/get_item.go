package inventoryapi

import (
	"context"

	"github.com/insukuro/marketplace_v2/internal/pb/inventory"
)

func (s *GRPCServer) GetItem(ctx context.Context, request *inventory.GetItemRequest) (*inventory.GetItemResponse, error) {
	item, err := s.service.GetItem(ctx, request.GetItemId())
	if err != nil {
		return nil, err
	}

	return &inventory.GetItemResponse{
		ItemId:   item.ID,
		Name:     item.Name,
		Quantity: item.Quantity,
		Price:    item.Price,
	}, nil
}
