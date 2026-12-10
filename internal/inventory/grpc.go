package inventory

import (
	"context"

	"github.com/Domenick1991/marketplace_v2/internal/pb/inventory"
)

// GRPCServer реализует контракты InventoryService через gRPC.
type GRPCServer struct {
	inventory.UnimplementedInventoryServiceServer
	service *Service
}

// NewGRPCServer создаёт gRPC адаптер для сервиса остатков.
func NewGRPCServer(service *Service) *GRPCServer {
	return &GRPCServer{service: service}
}

// CheckStock атомарно проверяет остаток и выполняет резервирование.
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

// UpsertItem принимает каталог товара через gRPC.
func (s *GRPCServer) UpsertItem(ctx context.Context, request *inventory.UpsertItemRequest) (*inventory.UpsertItemResponse, error) {
	id, err := s.service.UpsertItem(ctx, Item{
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

// GetItem возвращает состояние товара через gRPC.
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
