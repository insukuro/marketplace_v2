package orderapi

import (
	"context"

	"github.com/insukuro/marketplace_v2/internal/pb/orders"
)

func (s *GRPCServer) CreateOrder(ctx context.Context, request *orders.CreateOrderRequest) (*orders.CreateOrderResponse, error) {
	order, err := s.service.Create(ctx, request.GetUserId(), request.GetItemId(), request.GetQuantity())
	if err != nil {
		return nil, err
	}

	return &orders.CreateOrderResponse{
		OrderId: order.ID,
		Status:  order.Status,
		Total:   order.Total,
	}, nil
}
