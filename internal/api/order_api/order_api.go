package orderapi

import (
	"context"

	"github.com/insukuro/marketplace_v2/internal/pb/orders"
	"github.com/insukuro/marketplace_v2/internal/services/order_service"
)

type GRPCServer struct {
	orders.UnimplementedOrderServiceServer
	service *orderservice.Service
}

func NewGRPCServer(service *orderservice.Service) *GRPCServer {
	return &GRPCServer{service: service}
}

func (s *GRPCServer) CreateOrder(ctx context.Context, request *orders.CreateOrderRequest) (*orders.CreateOrderResponse, error) {
	order, err := s.service.Create(ctx, request.UserId, request.ItemId, request.Quantity)
	if err != nil {
		return nil, err
	}

	return &orders.CreateOrderResponse{
		OrderId: order.ID,
		Status:  order.Status,
		Total:   order.Total,
	}, nil
}

func (s *GRPCServer) GetOrder(ctx context.Context, request *orders.GetOrderRequest) (*orders.GetOrderResponse, error) {
	order, err := s.service.Get(ctx, request.OrderId)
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
