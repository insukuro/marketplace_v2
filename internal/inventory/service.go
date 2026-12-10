package inventory

import (
	"context"
	"fmt"
)

type StorageInterface interface {
	UpsertItem(ctx context.Context, item Item) (uint64, error)
	GetItem(ctx context.Context, itemID uint64) (Item, error)
	CheckAndReserve(ctx context.Context, orderID, itemID uint64, quantity int32) (Item, bool, error)
}

type Service struct {
	storage StorageInterface
}

// NewService создаёт бизнес-сервис остатков.
func NewService(storage StorageInterface) *Service {
	return &Service{storage: storage}
}

// UpsertItem проверяет обязательные данные и сохраняет товар.
func (s *Service) UpsertItem(ctx context.Context, item Item) (uint64, error) {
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

// GetItem возвращает товар из хранилища.
func (s *Service) GetItem(ctx context.Context, itemID uint64) (Item, error) {
	if itemID == 0 {
		return Item{}, fmt.Errorf("item_id обязателен")
	}
	return s.storage.GetItem(ctx, itemID)
}

// CheckAndReserve проверяет остаток и выполняет атомарное списание.
func (s *Service) CheckAndReserve(ctx context.Context, orderID, itemID uint64, quantity int32) (Item, bool, error) {
	if itemID == 0 {
		return Item{}, false, fmt.Errorf("item_id обязателен")
	}
	if quantity <= 0 {
		return Item{}, false, fmt.Errorf("quantity должен быть положительным")
	}
	return s.storage.CheckAndReserve(ctx, orderID, itemID, quantity)
}
