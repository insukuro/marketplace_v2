package inventory

import (
	"context"
	"sync"
	"testing"

	inventorypb "github.com/insukuro/marketplace_v2/internal/pb/inventory"
)

type racingStorage struct {
	mutex    sync.Mutex
	quantity int32
	price    int64
	name     string
}

func (s *racingStorage) UpsertItem(ctx context.Context, item Item) (uint64, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.quantity = item.Quantity
	s.price = item.Price
	s.name = item.Name
	return item.ID, nil
}

func (s *racingStorage) GetItem(ctx context.Context, itemID uint64) (Item, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return Item{ID: itemID, Name: s.name, Quantity: s.quantity, Price: s.price}, nil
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
	tests := []Item{
		{},
		{ID: 1},
		{ID: 1, Name: "Товар", Quantity: -1},
		{ID: 1, Name: "Товар", Quantity: 1, Price: -1},
	}
	for _, item := range tests {
		if _, err := service.UpsertItem(context.Background(), item); err == nil {
			t.Fatalf("ожидалась ошибка валидации для товара %+v", item)
		}
	}
}

func TestInventoryServiceMethods(t *testing.T) {
	storage := &racingStorage{quantity: 5, price: 300}
	service := NewService(storage)

	id, err := service.UpsertItem(context.Background(), Item{ID: 10, Name: "Сыр", Quantity: 5, Price: 300})
	if err != nil || id != 10 {
		t.Fatalf("ошибка сохранения товара: id=%d err=%v", id, err)
	}

	item, err := service.GetItem(context.Background(), 10)
	if err != nil || item.Name == "" {
		t.Fatalf("ошибка чтения товара: %+v err=%v", item, err)
	}

	item, available, err := service.CheckAndReserve(context.Background(), 1, 10, 2)
	if err != nil || !available || item.Quantity != 3 {
		t.Fatalf("ошибка резерва: %+v available=%v err=%v", item, available, err)
	}

	if _, err := service.GetItem(context.Background(), 0); err == nil {
		t.Fatal("ожидалась ошибка для нулевого item_id")
	}
	if _, _, err := service.CheckAndReserve(context.Background(), 1, 0, 1); err == nil {
		t.Fatal("ожидалась ошибка для нулевого item_id")
	}
	if _, _, err := service.CheckAndReserve(context.Background(), 1, 10, 0); err == nil {
		t.Fatal("ожидалась ошибка для нулевого quantity")
	}
}

func TestInventoryGRPCServer(t *testing.T) {
	storage := &racingStorage{quantity: 5, price: 300}
	server := NewGRPCServer(NewService(storage))

	upserted, err := server.UpsertItem(context.Background(), &inventorypb.UpsertItemRequest{
		ItemId: 10, Name: "Сыр", Quantity: 5, Price: 300,
	})
	if err != nil || upserted.ItemId != 10 {
		t.Fatalf("unexpected upsert result: %+v err=%v", upserted, err)
	}

	checked, err := server.CheckStock(context.Background(), &inventorypb.CheckStockRequest{
		OrderId: 1, ItemId: 10, Quantity: 2,
	})
	if err != nil || !checked.Available || checked.RemainingQuantity != 3 {
		t.Fatalf("unexpected stock result: %+v err=%v", checked, err)
	}

	got, err := server.GetItem(context.Background(), &inventorypb.GetItemRequest{ItemId: 10})
	if err != nil || got.ItemId != 10 {
		t.Fatalf("unexpected get result: %+v err=%v", got, err)
	}

	if _, err := server.GetItem(context.Background(), &inventorypb.GetItemRequest{}); err == nil {
		t.Fatal("gRPC GetItem должна возвращать ошибку валидации")
	}
}
