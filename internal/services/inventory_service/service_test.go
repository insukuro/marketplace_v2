package inventoryservice_test

import (
	"context"
	"sync"
	"testing"

	inventoryapi "github.com/insukuro/marketplace_v2/internal/api/inventory_api"
	"github.com/insukuro/marketplace_v2/internal/models"
	inventorypb "github.com/insukuro/marketplace_v2/internal/pb/inventory"
	inventoryservice "github.com/insukuro/marketplace_v2/internal/services/inventory_service"
)

type racingStorage struct {
	sales    models.Sales
	mutex    sync.Mutex
	quantity int32
	price    int64
	name     string
}

// ListItems implements [inventoryservice.Storage].
func (s *racingStorage) ListItems(ctx context.Context, limit int32, offset int32) ([]models.Item, int64, error) {
	panic("unimplemented")
}

func (s *racingStorage) GetSales(context.Context, uint64) (models.Sales, error) {
	return s.sales, nil
}

func TestGetSales(t *testing.T) {
	storage := &racingStorage{sales: models.Sales{Orders: 1, Quantity: 3, Revenue: 9000}}
	server := inventoryapi.NewGRPCServer(inventoryservice.NewService(storage))
	result, err := server.GetSales(context.Background(), &inventorypb.GetItemRequest{ItemId: 1})
	if err != nil || result.Orders != 1 || result.Quantity != 3 || result.Revenue != 9000 {
		t.Fatalf("GetSales: %v, %v", result, err)
	}
}

func (s *racingStorage) UpsertItem(ctx context.Context, item models.Item) (uint64, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.quantity = item.Quantity
	s.price = item.Price
	s.name = item.Name
	return item.ID, nil
}

func (s *racingStorage) GetItem(ctx context.Context, itemID uint64) (models.Item, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return models.Item{ID: itemID, Name: s.name, Quantity: s.quantity, Price: s.price}, nil
}

func (s *racingStorage) CheckAndReserve(ctx context.Context, orderID, itemID uint64, quantity int32) (models.Item, bool, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.quantity < quantity {
		return models.Item{ID: itemID, Quantity: s.quantity, Price: s.price}, false, models.ErrNotEnoughStock
	}

	s.quantity -= quantity
	return models.Item{ID: itemID, Quantity: s.quantity, Price: s.price}, true, nil
}

func TestConcurrentReservationsDoNotOversell(t *testing.T) {
	storage := &racingStorage{quantity: 1, price: 100}
	service := inventoryservice.NewService(storage)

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
	service := inventoryservice.NewService(storage)
	tests := []models.Item{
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
	service := inventoryservice.NewService(storage)

	id, err := service.UpsertItem(context.Background(), models.Item{ID: 10, Name: "Сыр", Quantity: 5, Price: 300})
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
	server := inventoryapi.NewGRPCServer(inventoryservice.NewService(storage))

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

func TestCheckStockWithoutOrder(t *testing.T) {
	storage := &racingStorage{quantity: 3}
	service := inventoryservice.NewService(storage)
	for _, quantity := range []int32{2, 4} {
		item, available, err := service.CheckAndReserve(t.Context(), 0, 1, quantity)
		if err != nil || available != (quantity <= 3) || item.Quantity != 3 || storage.quantity != 3 {
			t.Fatalf("check: %+v, %v, %v", item, available, err)
		}
	}
}
