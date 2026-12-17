package orderservice

import (
	"context"
	"errors"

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
