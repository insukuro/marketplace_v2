package order

import (
	"context"
	"errors"
	"fmt"

	"github.com/segmentio/kafka-go"
)

var ErrStockUnavailable = errors.New("товар недоступен")

type StorageInterface interface {
	Create(ctx context.Context, order Order) (Order, error)
	Get(ctx context.Context, orderID uint64) (Order, error)
	Confirm(ctx context.Context, orderID uint64, total int64) error
}

type InventoryInterface interface {
	CheckAndReserve(ctx context.Context, orderID, itemID uint64, quantity int32) (int64, bool, error)
}

type EventPublisher interface {
	Publish(ctx context.Context, key []byte, value []byte) error
}

type Service struct {
	storage   StorageInterface
	inventory InventoryInterface
	publisher EventPublisher
}

// NewService собирает заказной сервис из хранилища, остатков и Kafka.
func NewService(storage StorageInterface, inventory InventoryInterface, publisher EventPublisher) *Service {
	return &Service{
		storage:   storage,
		inventory: inventory,
		publisher: publisher,
	}
}

// Create проверяет данные, резервирует товар и публикует событие после сохранения заказа.
func (s *Service) Create(ctx context.Context, userID, itemID uint64, quantity int32) (Order, error) {
	if userID == 0 {
		return Order{}, fmt.Errorf("user_id обязателен")
	}
	if itemID == 0 {
		return Order{}, fmt.Errorf("item_id обязателен")
	}
	if quantity <= 0 {
		return Order{}, fmt.Errorf("quantity должен быть положительным")
	}

	draft := Order{
		UserID:   userID,
		ItemID:   itemID,
		Quantity: quantity,
		Status:   "pending",
	}

	draft, err := s.storage.Create(ctx, draft)
	if err != nil {
		return Order{}, err
	}

	price, available, err := s.inventory.CheckAndReserve(ctx, draft.ID, itemID, quantity)
	if err != nil {
		return Order{}, err
	}
	if !available {
		return Order{}, ErrStockUnavailable
	}

	draft.Total = price * int64(quantity)
	draft.Status = "confirmed"
	if err := s.storage.Confirm(ctx, draft.ID, draft.Total); err != nil {
		return Order{}, err
	}

	value := []byte(fmt.Sprintf(`{"order_id":%d,"item_id":%d,"quantity":%d,"total":%d}`,
		draft.ID,
		draft.ItemID,
		draft.Quantity,
		draft.Total,
	))
	if err := s.publisher.Publish(ctx, []byte(fmt.Sprintf("%d", draft.ID)), value); err != nil {
		return Order{}, err
	}

	return draft, nil
}

// Get возвращает заказ по идентификатору.
func (s *Service) Get(ctx context.Context, orderID uint64) (Order, error) {
	if orderID == 0 {
		return Order{}, ErrOrderNotFound
	}
	return s.storage.Get(ctx, orderID)
}

type KafkaPublisher struct {
	writer *kafka.Writer
}

// NewKafkaPublisher создаёт стандартный Kafka writer.
func NewKafkaPublisher(brokers []string, topic string) *KafkaPublisher {
	return &KafkaPublisher{
		writer: &kafka.Writer{
			Addr:  kafka.TCP(brokers...),
			Topic: topic,
		},
	}
}

// Publish отправляет событие order.created.
func (p *KafkaPublisher) Publish(ctx context.Context, key []byte, value []byte) error {
	return p.writer.WriteMessages(ctx, kafka.Message{Key: key, Value: value})
}
