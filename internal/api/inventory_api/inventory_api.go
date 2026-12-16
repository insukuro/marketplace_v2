package inventoryapi

import (
	"context"

	"github.com/insukuro/marketplace_v2/internal/models"
	"github.com/insukuro/marketplace_v2/internal/pb/inventory"
	"github.com/insukuro/marketplace_v2/internal/services/inventory_service"
)

type GRPCServer struct {
	inventory.UnimplementedInventoryServiceServer
	service *inventoryservice.Service
}

func NewGRPCServer(service *inventoryservice.Service) *GRPCServer {
	return &GRPCServer{service: service}
}

func (s *GRPCServer) GetSales(ctx context.Context, request *inventory.GetItemRequest) (*inventory.GetSalesResponse, error) {
	sales, err := s.service.GetSales(ctx, request.ItemId)
	if err != nil {
		return nil, err
	}
	return &inventory.GetSalesResponse{
		Orders: sales.Orders, Quantity: sales.Quantity, Revenue: sales.Revenue,
	}, nil
}

func (s *GRPCServer) CheckStock(ctx context.Context, request *inventory.CheckStockRequest) (*inventory.CheckStockResponse, error) {
	item, available, err := s.service.CheckAndReserve(
		ctx,
		request.OrderId,
		request.ItemId,
		request.Quantity,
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

func (s *GRPCServer) UpsertItem(ctx context.Context, request *inventory.UpsertItemRequest) (*inventory.UpsertItemResponse, error) {
	id, err := s.service.UpsertItem(ctx, models.Item{
		ID:       request.ItemId,
		Name:     request.Name,
		Quantity: request.Quantity,
		Price:    request.Price,
	})
	if err != nil {
		return nil, err
	}

	return &inventory.UpsertItemResponse{ItemId: id}, nil
}

func (s *GRPCServer) GetItem(ctx context.Context, request *inventory.GetItemRequest) (*inventory.GetItemResponse, error) {
	item, err := s.service.GetItem(ctx, request.ItemId)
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
