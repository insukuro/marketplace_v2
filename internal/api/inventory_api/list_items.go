package inventoryapi

import (
	"context"

	"github.com/insukuro/marketplace_v2/internal/pb/inventory"
)

func (s *GRPCServer) ListItems(
	ctx context.Context,
	request *inventory.ListItemsRequest,
) (*inventory.ListItemsResponse, error) {

	items, total, err := s.service.ListItems(ctx, request.Limit, request.Offset)
	if err != nil {
		return nil, err
	}

	result := make([]*inventory.GetItemResponse, 0, len(items))

	for _, item := range items {
		result = append(result,
			&inventory.GetItemResponse{
				ItemId:   item.ID,
				Name:     item.Name,
				Quantity: item.Quantity,
				Price:    item.Price},
		)
	}

	return &inventory.ListItemsResponse{
		Items: result,
		Total: total,
	}, nil
}
