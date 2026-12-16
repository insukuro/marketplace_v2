package orderservice

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/insukuro/marketplace_v2/internal/models"
)

var ErrOrderNotFound = errors.New("заказ не найден")
var ErrStockUnavailable = errors.New("товар недоступен")

type Storage interface {
	Create(ctx context.Context, order models.Order) (models.Order, error)
	Get(ctx context.Context, orderID uint64) (models.Order, error)
	Confirm(ctx context.Context, orderID uint64, total int64) error
}

type Inventory interface {
	CheckAndReserve(ctx context.Context, orderID, itemID uint64, quantity int32) (int64, bool, error)
}

type EventPublisher interface {
	Publish(ctx context.Context, key []byte, value []byte) error
}

type Service struct {
	storage   Storage
	inventory Inventory
	publisher EventPublisher
}

func NewService(storage Storage, inventory Inventory, publisher EventPublisher) *Service {
	return &Service{
		storage:   storage,
		inventory: inventory,
		publisher: publisher,
	}
}

func (s *Service) Create(ctx context.Context, userID, itemID uint64, quantity int32) (models.Order, error) {
	if userID == 0 {
		return models.Order{}, fmt.Errorf("user_id обязателен")
	}
	if itemID == 0 {
		return models.Order{}, fmt.Errorf("item_id обязателен")
	}
	if quantity <= 0 {
		return models.Order{}, fmt.Errorf("quantity должен быть положительным")
	}

	draft := models.Order{
		UserID:   userID,
		ItemID:   itemID,
		Quantity: quantity,
		Status:   "pending",
	}

	draft, err := s.storage.Create(ctx, draft)
	if err != nil {
		return models.Order{}, err
	}

	price, available, err := s.inventory.CheckAndReserve(ctx, draft.ID, itemID, quantity)
	if err != nil {
		return models.Order{}, err
	}
	if !available {
		return models.Order{}, ErrStockUnavailable
	}

	draft.Total = price * int64(quantity)
	draft.Status = "confirmed"
	if err := s.storage.Confirm(ctx, draft.ID, draft.Total); err != nil {
		return models.Order{}, err
	}

	value, err := json.Marshal(models.OrderCreated{
		OrderID: draft.ID, ItemID: draft.ItemID, Quantity: draft.Quantity, Total: draft.Total,
	})
	if err != nil {
		return models.Order{}, err
	}
	if err := s.publisher.Publish(ctx, []byte(fmt.Sprintf("%d", draft.ID)), value); err != nil {
		return models.Order{}, err
	}

	return draft, nil
}

func (s *Service) Get(ctx context.Context, orderID uint64) (models.Order, error) {
	if orderID == 0 {
		return models.Order{}, ErrOrderNotFound
	}
	return s.storage.Get(ctx, orderID)
}
