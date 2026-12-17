package orderapi

import (
	"context"
	"errors"
	"testing"

	"github.com/insukuro/marketplace_v2/internal/models"
	"github.com/insukuro/marketplace_v2/internal/pb/orders"
	orderservice "github.com/insukuro/marketplace_v2/internal/services/order_service"
)

type apiStorage struct {
	order models.Order
	err   error
}

func (s *apiStorage) Create(_ context.Context, order models.Order) (models.Order, error) {
	if s.err != nil {
		return models.Order{}, s.err
	}
	order.ID = 17
	s.order = order
	return order, nil
}

func (s *apiStorage) Get(context.Context, uint64) (models.Order, error) {
	return s.order, s.err
}

func (s *apiStorage) Confirm(_ context.Context, orderID uint64, total int64) error {
	if s.err != nil {
		return s.err
	}
	s.order.ID = orderID
	s.order.Total = total
	s.order.Status = "confirmed"
	return nil
}

type apiInventory struct{}

func (apiInventory) CheckAndReserve(context.Context, uint64, uint64, int32) (int64, bool, error) {
	return 125, true, nil
}

type apiPublisher struct{}

func (apiPublisher) Publish(context.Context, []byte, []byte) error { return nil }

func TestGRPCServerMethods(t *testing.T) {
	ctx := context.Background()
	storage := &apiStorage{}
	service := orderservice.NewService(storage, apiInventory{}, apiPublisher{})
	server := NewGRPCServer(service)

	created, err := server.CreateOrder(ctx, &orders.CreateOrderRequest{UserId: 2, ItemId: 9, Quantity: 3})
	if err != nil || created.OrderId != 17 || created.Status != "confirmed" || created.Total != 375 {
		t.Fatalf("CreateOrder = %+v, %v", created, err)
	}

	fetched, err := server.GetOrder(ctx, &orders.GetOrderRequest{OrderId: created.OrderId})
	if err != nil || fetched.OrderId != 17 || fetched.UserId != 2 || fetched.ItemId != 9 ||
		fetched.Quantity != 3 || fetched.Total != 375 || fetched.Status != "confirmed" {
		t.Fatalf("GetOrder = %+v, %v", fetched, err)
	}

	storage.err = errors.New("storage unavailable")
	if response, err := server.CreateOrder(ctx, &orders.CreateOrderRequest{UserId: 2, ItemId: 9, Quantity: 1}); response != nil || !errors.Is(err, storage.err) {
		t.Fatalf("CreateOrder error = %+v, %v", response, err)
	}
	if response, err := server.GetOrder(ctx, &orders.GetOrderRequest{OrderId: 17}); response != nil || !errors.Is(err, storage.err) {
		t.Fatalf("GetOrder error = %+v, %v", response, err)
	}
}
