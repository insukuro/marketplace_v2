package pgstorage

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/insukuro/marketplace_v2/internal/models"
)

func TestConcurrentReservationsPostgres(t *testing.T) {
	pool := testDatabase(t)
	storage, err := NewInventoryStorage(pool)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	item := models.Item{ID: 1, Name: "Клавиатура", Quantity: 10, Price: 3000}
	if _, err := storage.UpsertItem(ctx, item); err != nil {
		t.Fatal(err)
	}

	const orderID, quantity = 7, 3
	var workers sync.WaitGroup
	start := make(chan struct{})
	for range 10 {
		workers.Go(func() {
			<-start
			got, reserved, err := storage.CheckAndReserve(ctx, orderID, item.ID, quantity)
			if err != nil || !reserved || got.Quantity != item.Quantity-quantity {
				t.Errorf("reserve: %+v, %v, %v", got, reserved, err)
			}
		})
	}
	close(start)
	workers.Wait()

	remaining, err := storage.GetItem(ctx, item.ID)
	if err != nil || remaining.Quantity != item.Quantity-quantity {
		t.Fatalf("remaining: %+v, %v", remaining, err)
	}
	remaining.Price++
	if _, err := storage.UpsertItem(ctx, remaining); err != nil {
		t.Fatal(err)
	}
	replay, ok, err := storage.CheckAndReserve(ctx, orderID, item.ID, quantity)
	if err != nil || !ok || replay.Price != item.Price {
		t.Fatalf("replayed price: %d, %v, %v", replay.Price, ok, err)
	}
	if _, _, err := storage.CheckAndReserve(ctx, orderID, item.ID, quantity+1); !errors.Is(err, models.ErrReservationConflict) {
		t.Fatalf("changed quantity: %v", err)
	}
	if _, _, err := storage.CheckAndReserve(ctx, orderID+1, item.ID, item.Quantity); !errors.Is(err, models.ErrNotEnoughStock) {
		t.Fatalf("shortage: %v", err)
	}
	if _, ok, err := storage.CheckAndReserve(ctx, orderID+1, item.ID, 1); err != nil || !ok {
		t.Fatalf("retry after rollback: %v, %v", ok, err)
	}
}

func testDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_POSTGRES_URL")
	if dsn == "" {
		t.Skip("для интеграционного теста задайте TEST_POSTGRES_URL")
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("inventory_test_%d", time.Now().UnixNano())
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(t.Context(), "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	return pool
}
