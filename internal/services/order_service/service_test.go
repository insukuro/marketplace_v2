package orderservice_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	orderapi "github.com/insukuro/marketplace_v2/internal/api/order_api"
	"github.com/insukuro/marketplace_v2/internal/models"
	orderspb "github.com/insukuro/marketplace_v2/internal/pb/orders"
	orderservice "github.com/insukuro/marketplace_v2/internal/services/order_service"
)

type orderMemoryStorage struct {
	mutex      sync.Mutex
	next       uint64
	order      models.Order
	createErr  error
	confirmErr error
}

func (s *orderMemoryStorage) Create(ctx context.Context, order models.Order) (models.Order, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.createErr != nil {
		return models.Order{}, s.createErr
	}
	s.next++
	order.ID = s.next
	s.order = order
	return order, nil
}

func (s *orderMemoryStorage) Get(ctx context.Context, orderID uint64) (models.Order, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.order, nil
}

func (s *orderMemoryStorage) Confirm(ctx context.Context, orderID uint64, total int64) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.confirmErr != nil {
		return s.confirmErr
	}
	s.order.Status = "confirmed"
	s.order.Total = total
	return nil
}

type inventoryMemory struct {
	price       int64
	available   bool
	err         error
	unavailable bool
}

func (i *inventoryMemory) CheckAndReserve(ctx context.Context, orderID, itemID uint64, quantity int32) (int64, bool, error) {
	price := i.price
	if price == 0 {
		price = 250
	}
	available := i.available
	if i.unavailable {
		available = false
	} else if !i.available && i.err == nil {
		available = true
	}
	return price, available, i.err
}

type publisherMemory struct{ err error }

func (p *publisherMemory) Publish(ctx context.Context, key []byte, value []byte) error {
	return p.err
}

func TestCreateOrder(t *testing.T) {
	storage := &orderMemoryStorage{}
	service := orderservice.NewService(storage, &inventoryMemory{}, &publisherMemory{})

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
	service := orderservice.NewService(&orderMemoryStorage{}, &inventoryMemory{}, &publisherMemory{})

	tests := []struct {
		userID, itemID uint64
		quantity       int32
	}{
		{0, 10, 1},
		{1, 0, 1},
		{1, 10, 0},
	}
	for _, tt := range tests {
		if _, err := service.Create(context.Background(), tt.userID, tt.itemID, tt.quantity); err == nil {
			t.Fatalf("ожидалась ошибка валидации: %+v", tt)
		}
	}
}

func TestCreateOrderFailurePaths(t *testing.T) {
	t.Run("storage create", func(t *testing.T) {
		expected := errors.New("create failed")
		service := orderservice.NewService(&orderMemoryStorage{createErr: expected}, &inventoryMemory{}, &publisherMemory{})
		if _, err := service.Create(context.Background(), 1, 10, 1); !errors.Is(err, expected) {
			t.Fatalf("ожидалась ошибка create, получили %v", err)
		}
	})

	t.Run("confirm failed", func(t *testing.T) {
		expected := errors.New("confirm failed")
		service := orderservice.NewService(&orderMemoryStorage{confirmErr: expected}, &inventoryMemory{}, &publisherMemory{})
		if _, err := service.Create(context.Background(), 1, 10, 1); !errors.Is(err, expected) {
			t.Fatalf("ожидалась ошибка confirm, получили %v", err)
		}
	})

	t.Run("stock unavailable", func(t *testing.T) {
		service := orderservice.NewService(&orderMemoryStorage{}, &inventoryMemory{unavailable: true}, &publisherMemory{})
		if _, err := service.Create(context.Background(), 1, 10, 1); !errors.Is(err, orderservice.ErrStockUnavailable) {
			t.Fatalf("ожидалась orderservice.ErrStockUnavailable, получили %v", err)
		}
	})

	t.Run("inventory error", func(t *testing.T) {
		expected := errors.New("inventory unavailable")
		service := orderservice.NewService(&orderMemoryStorage{}, &inventoryMemory{err: expected}, &publisherMemory{})
		if _, err := service.Create(context.Background(), 1, 10, 1); !errors.Is(err, expected) {
			t.Fatalf("ожидалась ошибка inventory, получили %v", err)
		}
	})

	t.Run("publisher error", func(t *testing.T) {
		expected := errors.New("publish failed")
		service := orderservice.NewService(&orderMemoryStorage{}, &inventoryMemory{}, &publisherMemory{err: expected})
		if _, err := service.Create(context.Background(), 1, 10, 1); !errors.Is(err, expected) {
			t.Fatalf("ожидалась ошибка publisher, получили %v", err)
		}
	})
}

func TestOrderGetAndGRPC(t *testing.T) {
	storage := &orderMemoryStorage{next: 1, order: models.Order{ID: 1, UserID: 2, ItemID: 3, Quantity: 4, Total: 100, Status: "confirmed"}}
	service := orderservice.NewService(storage, &inventoryMemory{}, &publisherMemory{})

	if _, err := service.Get(context.Background(), 0); !errors.Is(err, orderservice.ErrOrderNotFound) {
		t.Fatalf("ожидалась orderservice.ErrOrderNotFound, получили %v", err)
	}
	got, err := service.Get(context.Background(), 1)
	if err != nil || got.ID != 1 {
		t.Fatalf("unexpected get result: %+v err=%v", got, err)
	}

	server := orderapi.NewGRPCServer(service)
	created, err := server.CreateOrder(context.Background(), &orderspb.CreateOrderRequest{UserId: 2, ItemId: 3, Quantity: 4})
	if err != nil || created.Status != "confirmed" {
		t.Fatalf("unexpected create result: %+v err=%v", created, err)
	}
	fetched, err := server.GetOrder(context.Background(), &orderspb.GetOrderRequest{OrderId: created.OrderId})
	if err != nil || fetched.OrderId == 0 {
		t.Fatalf("unexpected gRPC get: %+v err=%v", fetched, err)
	}
}
