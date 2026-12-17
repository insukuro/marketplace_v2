package inventoryapi

import (
	"context"

	"github.com/insukuro/marketplace_v2/internal/models"
	"github.com/insukuro/marketplace_v2/internal/pb/inventory"
)

func (s *GRPCServer) UpsertItem(ctx context.Context, request *inventory.UpsertItemRequest) (*inventory.UpsertItemResponse, error) {
	id, err := s.service.UpsertItem(ctx, models.Item{
		ID:       request.GetItemId(),
		Name:     request.GetName(),
		Quantity: request.GetQuantity(),
		Price:    request.GetPrice(),
	})
	if err != nil {
		return nil, err
	}

	return &inventory.UpsertItemResponse{ItemId: id}, nil
}
