package order

import (
	"context"
	"sync"
	"testing"
)

type orderMemoryStorage struct {
	mutex sync.Mutex
	next  uint64
	order Order
}

func (s *orderMemoryStorage) Create(ctx context.Context, order Order) (Order, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.next++
	order.ID = s.next
	s.order = order
	return order, nil
}

func (s *orderMemoryStorage) Get(ctx context.Context, orderID uint64) (Order, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.order, nil
}

func (s *orderMemoryStorage) Confirm(ctx context.Context, orderID uint64, total int64) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.order.Status = "confirmed"
	s.order.Total = total
	return nil
}

type inventoryMemory struct{}

func (i *inventoryMemory) CheckAndReserve(ctx context.Context, orderID, itemID uint64, quantity int32) (int64, bool, error) {
	return 250, true, nil
}

type publisherMemory struct{}

func (p *publisherMemory) Publish(ctx context.Context, key []byte, value []byte) error {
	return nil
}

func TestCreateOrder(t *testing.T) {
	storage := &orderMemoryStorage{}
	service := NewService(storage, &inventoryMemory{}, &publisherMemory{})

	order, err := service.Create(context.Background(), 1, 10, 2)
	if err != nil {
		t.Fatal(err)
	}
	if order.Status != "confirmed" {
		t.Fatalf("ожидался подтверждённый заказ, получили %s", order.Status)
	}
	if order.Total != 500 {
		t.Fatalf("ожидалась сумма 500, получили %d", order.Total)
	}
}

func TestCreateOrderValidatesInput(t *testing.T) {
	service := NewService(&orderMemoryStorage{}, &inventoryMemory{}, &publisherMemory{})

	_, err := service.Create(context.Background(), 0, 10, 1)
	if err == nil {
		t.Fatal("ожидалась ошибка для пустого user_id")
	}
}
