package inventoryapi

import (
	"context"
	"errors"
	"testing"

	"github.com/insukuro/marketplace_v2/internal/models"
	"github.com/insukuro/marketplace_v2/internal/pb/inventory"
	inventoryservice "github.com/insukuro/marketplace_v2/internal/services/inventory_service"
)

type apiStorage struct {
	item  models.Item
	sales models.Sales
	err   error
}

// ListItems implements [inventoryservice.Storage].
func (s *apiStorage) ListItems(ctx context.Context, limit int32, offset int32) ([]models.Item, int64, error) {
	panic("unimplemented")
}

func (s *apiStorage) GetSales(context.Context, uint64) (models.Sales, error) {
	return s.sales, s.err
}

func (s *apiStorage) UpsertItem(_ context.Context, item models.Item) (uint64, error) {
	return item.ID, s.err
}

func (s *apiStorage) GetItem(context.Context, uint64) (models.Item, error) {
	return s.item, s.err
}

func (s *apiStorage) CheckAndReserve(context.Context, uint64, uint64, int32) (models.Item, bool, error) {
	return s.item, true, s.err
}

func TestGRPCServerMethods(t *testing.T) {
	ctx := context.Background()
	storage := &apiStorage{
		item:  models.Item{ID: 7, Name: "Keyboard", Quantity: 4, Price: 250},
		sales: models.Sales{Orders: 2, Quantity: 5, Revenue: 1250},
	}
	server := NewGRPCServer(inventoryservice.NewService(storage))

	sales, err := server.GetSales(ctx, &inventory.GetItemRequest{ItemId: 7})
	if err != nil || sales.Orders != 2 || sales.Quantity != 5 || sales.Revenue != 1250 {
		t.Fatalf("GetSales = %+v, %v", sales, err)
	}

	stock, err := server.CheckStock(ctx, &inventory.CheckStockRequest{OrderId: 3, ItemId: 7, Quantity: 2})
	if err != nil || !stock.Available || stock.ItemId != 7 || stock.RemainingQuantity != 4 || stock.Price != 250 {
		t.Fatalf("CheckStock = %+v, %v", stock, err)
	}

	upserted, err := server.UpsertItem(ctx, &inventory.UpsertItemRequest{
		ItemId: 7, Name: "Keyboard", Quantity: 4, Price: 250,
	})
	if err != nil || upserted.ItemId != 7 {
		t.Fatalf("UpsertItem = %+v, %v", upserted, err)
	}

	item, err := server.GetItem(ctx, &inventory.GetItemRequest{ItemId: 7})
	if err != nil || item.ItemId != 7 || item.Name != "Keyboard" || item.Quantity != 4 || item.Price != 250 {
		t.Fatalf("GetItem = %+v, %v", item, err)
	}

	storage.err = errors.New("storage unavailable")
	if response, err := server.GetSales(ctx, &inventory.GetItemRequest{ItemId: 7}); response != nil || !errors.Is(err, storage.err) {
		t.Fatalf("GetSales error = %+v, %v", response, err)
	}
	if response, err := server.CheckStock(ctx, &inventory.CheckStockRequest{ItemId: 7, Quantity: 1}); response != nil || !errors.Is(err, storage.err) {
		t.Fatalf("CheckStock error = %+v, %v", response, err)
	}
	if response, err := server.UpsertItem(ctx, &inventory.UpsertItemRequest{ItemId: 7, Name: "Keyboard"}); response != nil || !errors.Is(err, storage.err) {
		t.Fatalf("UpsertItem error = %+v, %v", response, err)
	}
	if response, err := server.GetItem(ctx, &inventory.GetItemRequest{ItemId: 7}); response != nil || !errors.Is(err, storage.err) {
		t.Fatalf("GetItem error = %+v, %v", response, err)
	}
}
