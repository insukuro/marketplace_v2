package orderapi

import (
	"context"

	"github.com/insukuro/marketplace_v2/internal/pb/orders"
)

func (s *GRPCServer) GetOrder(ctx context.Context, request *orders.GetOrderRequest) (*orders.GetOrderResponse, error) {
	order, err := s.service.Get(ctx, request.GetOrderId())
	if err != nil {
		return nil, err
	}

	return &orders.GetOrderResponse{
		OrderId:  order.ID,
		UserId:   order.UserID,
		ItemId:   order.ItemID,
		Quantity: order.Quantity,
		Total:    order.Total,
		Status:   order.Status,
	}, nil
}
