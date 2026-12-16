package inventoryservice

import (
	"context"
	"fmt"

	"github.com/insukuro/marketplace_v2/internal/models"
)

type Storage interface {
	GetSales(ctx context.Context, itemID uint64) (models.Sales, error)
	UpsertItem(ctx context.Context, item models.Item) (uint64, error)
	GetItem(ctx context.Context, itemID uint64) (models.Item, error)
	CheckAndReserve(ctx context.Context, orderID, itemID uint64, quantity int32) (models.Item, bool, error)
}

func (s *Service) GetSales(ctx context.Context, itemID uint64) (models.Sales, error) {
	if itemID == 0 {
		return models.Sales{}, fmt.Errorf("item_id обязателен")
	}
	return s.storage.GetSales(ctx, itemID)
}

type Service struct {
	storage Storage
}

func NewService(storage Storage) *Service {
	return &Service{storage: storage}
}

func (s *Service) UpsertItem(ctx context.Context, item models.Item) (uint64, error) {
	if item.ID == 0 {
		return 0, fmt.Errorf("item_id обязателен")
	}
	if item.Name == "" {
		return 0, fmt.Errorf("name обязателен")
	}
	if item.Quantity < 0 {
		return 0, fmt.Errorf("qty не может быть отрицательным")
	}
	if item.Price < 0 {
		return 0, fmt.Errorf("price не может быть отрицательным")
	}

	return s.storage.UpsertItem(ctx, item)
}

func (s *Service) GetItem(ctx context.Context, itemID uint64) (models.Item, error) {
	if itemID == 0 {
		return models.Item{}, fmt.Errorf("item_id обязателен")
	}
	return s.storage.GetItem(ctx, itemID)
}

func (s *Service) CheckAndReserve(ctx context.Context, orderID, itemID uint64, quantity int32) (models.Item, bool, error) {
	if itemID == 0 {
		return models.Item{}, false, fmt.Errorf("item_id обязателен")
	}
	if quantity <= 0 {
		return models.Item{}, false, fmt.Errorf("quantity должен быть положительным")
	}
	return s.storage.CheckAndReserve(ctx, orderID, itemID, quantity)
}
