package inventoryclient

import (
	"context"
	"errors"
	"testing"

	"google.golang.org/grpc"

	inventorypb "github.com/insukuro/marketplace_v2/internal/pb/inventory"
)

type inventoryServiceClientMock struct {
	inventorypb.InventoryServiceClient
	response *inventorypb.CheckStockResponse
	err      error
}

func (m *inventoryServiceClientMock) CheckStock(context.Context, *inventorypb.CheckStockRequest, ...grpc.CallOption) (*inventorypb.CheckStockResponse, error) {
	return m.response, m.err
}
func (m *inventoryServiceClientMock) UpsertItem(context.Context, *inventorypb.UpsertItemRequest, ...grpc.CallOption) (*inventorypb.UpsertItemResponse, error) {
	return nil, nil
}
func (m *inventoryServiceClientMock) GetItem(context.Context, *inventorypb.GetItemRequest, ...grpc.CallOption) (*inventorypb.GetItemResponse, error) {
	return nil, nil
}

func TestInventoryClient(t *testing.T) {
	client := NewInventoryClient(&inventoryServiceClientMock{
		response: &inventorypb.CheckStockResponse{Price: 250, Available: true},
	})
	price, available, err := client.CheckAndReserve(context.Background(), 1, 10, 2)
	if err != nil || !available || price != 250 {
		t.Fatalf("unexpected result: price=%d available=%v err=%v", price, available, err)
	}

	expected := errors.New("grpc unavailable")
	client = NewInventoryClient(&inventoryServiceClientMock{err: expected})
	if _, _, err := client.CheckAndReserve(context.Background(), 1, 10, 2); !errors.Is(err, expected) {
		t.Fatalf("ожидалась ошибка gRPC, получили %v", err)
	}
}
