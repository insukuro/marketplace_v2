package order

import (
	"context"

	"github.com/Domenick1991/marketplace_v2/internal/pb/orders"
)

// GRPCServer реализует контракты OrderService.
type GRPCServer struct {
	orders.UnimplementedOrderServiceServer
	service *Service
}

// NewGRPCServer создаёт gRPC адаптер для сервиса заказов.
func NewGRPCServer(service *Service) *GRPCServer {
	return &GRPCServer{service: service}
}

// CreateOrder создаёт и подтверждает заказ.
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

// GetOrder возвращает сохранённый заказ.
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
