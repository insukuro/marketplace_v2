package inventory

import (
	"context"
	"sync"
	"testing"
)

type racingStorage struct {
	mutex    sync.Mutex
	quantity int32
	price    int64
}

func (s *racingStorage) UpsertItem(ctx context.Context, item Item) (uint64, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.quantity = item.Quantity
	s.price = item.Price
	return item.ID, nil
}

func (s *racingStorage) GetItem(ctx context.Context, itemID uint64) (Item, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return Item{ID: itemID, Quantity: s.quantity, Price: s.price}, nil
}

func (s *racingStorage) CheckAndReserve(ctx context.Context, orderID, itemID uint64, quantity int32) (Item, bool, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.quantity < quantity {
		return Item{ID: itemID, Quantity: s.quantity, Price: s.price}, false, ErrNotEnoughStock
	}

	s.quantity -= quantity
	return Item{ID: itemID, Quantity: s.quantity, Price: s.price}, true, nil
}

func TestConcurrentReservationsDoNotOversell(t *testing.T) {
	storage := &racingStorage{quantity: 1, price: 100}
	service := NewService(storage)

	var waitGroup sync.WaitGroup
	successCount := 0
	var resultMutex sync.Mutex

	for index := 0; index < 20; index++ {
		waitGroup.Add(1)
		go func(orderID uint64) {
			defer waitGroup.Done()
			_, available, err := service.CheckAndReserve(context.Background(), orderID, 10, 1)
			if err == nil && available {
				resultMutex.Lock()
				successCount++
				resultMutex.Unlock()
			}
		}(uint64(index + 1))
	}

	waitGroup.Wait()

	if successCount != 1 {
		t.Fatalf("ожидалось одно успешное резервирование, получили %d", successCount)
	}
	if storage.quantity != 0 {
		t.Fatalf("остаток должен стать нулём, получили %d", storage.quantity)
	}
}

func TestUpsertItemValidation(t *testing.T) {
	storage := &racingStorage{}
	service := NewService(storage)

	_, err := service.UpsertItem(context.Background(), Item{})
	if err == nil {
		t.Fatal("ожидалась ошибка для пустого товара")
	}
}
