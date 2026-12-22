package inventoryservice_test

import (
	"os"
	"testing"
	"time"

	"github.com/insukuro/marketplace_v2/internal/cache"
	"github.com/insukuro/marketplace_v2/internal/models"
	inventoryservice "github.com/insukuro/marketplace_v2/internal/services/inventory_service"
)

func TestItemCacheRedis(t *testing.T) {
	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("set TEST_REDIS_ADDR to run Redis integration test")
	}
	ctx := t.Context()
	id := uint64(time.Now().UnixNano())
	c := cache.NewItems(addr)
	defer c.Close()
	defer c.Delete(ctx, id)
	db := &racingStorage{quantity: 10, price: 3000, name: "Keyboard"}
	service := inventoryservice.NewServiceWithCache(db, c)
	check := func(want int32) {
		t.Helper()
		got, err := service.GetItem(ctx, id)
		if err != nil || got.Quantity != want {
			t.Fatalf("GetItem: %+v, %v", got, err)
		}
	}
	check(10)
	if _, ok := c.Get(ctx, id); !ok {
		t.Fatal("cache missing")
	}
	// Изменяем тестовое хранилище напрямую, чтобы отличить попадание в кэш от повторного чтения.
	db.quantity = 9
	check(10)
	if _, available, err := service.CheckAndReserve(ctx, 0, id, 10); err != nil || available {
		t.Fatal("stock check used stale cache")
	}
	if _, err := service.UpsertItem(ctx, models.Item{ID: id, Name: "Keyboard", Quantity: 8, Price: 3000}); err != nil {
		t.Fatal(err)
	}
	check(8)
	if _, _, err := service.CheckAndReserve(ctx, 1, id, 3); err != nil {
		t.Fatal(err)
	}
	check(5)
}

func TestItemCacheUnavailable(t *testing.T) {
	c := cache.NewItems("127.0.0.1:0")
	defer c.Close()
	service := inventoryservice.NewServiceWithCache(&racingStorage{quantity: 7}, c)
	item, err := service.GetItem(t.Context(), 42)
	if err != nil || item.Quantity != 7 {
		t.Fatalf("fallback: %+v, %v", item, err)
	}
}
