package pgstorage

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	pgxmock "github.com/pashagolub/pgxmock/v4"

	"github.com/insukuro/marketplace_v2/internal/models"
)

func TestRecordSaleReplay(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatal(err)
	}
	defer mock.Close()
	storage := &InventoryStorage{db: mock}
	event := models.OrderCreated{OrderID: 7, ItemID: 2, Quantity: 3, Total: 9000}
	for _, affected := range []int64{1, 0} {
		mock.ExpectExec(`INSERT INTO order_sales .* ON CONFLICT \(order_id\) DO NOTHING`).
			WithArgs(event.OrderID, event.ItemID, event.Quantity, event.Total).
			WillReturnResult(pgxmock.NewResult("INSERT", affected))
		if err := storage.RecordSale(context.Background(), event); err != nil {
			t.Fatal(err)
		}
	}
	mock.ExpectQuery("SELECT COUNT.*FROM order_sales WHERE item_id").WithArgs(event.ItemID).
		WillReturnRows(pgxmock.NewRows([]string{"orders", "qty", "revenue"}).AddRow(int64(1), int64(3), int64(9000)))
	got, err := storage.GetSales(context.Background(), event.ItemID)
	if err != nil || got != (models.Sales{Orders: 1, Quantity: 3, Revenue: 9000}) {
		t.Fatalf("GetSales: %v, %v", got, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestInventoryStorageMethods(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatal(err)
	}
	defer mock.Close()
	storage := &InventoryStorage{db: mock}

	mock.ExpectExec("CREATE TABLE IF NOT EXISTS items").WillReturnResult(pgxmock.NewResult("CREATE", 0))
	if err := storage.initTables(context.Background()); err != nil {
		t.Fatal(err)
	}

	mock.ExpectQuery("INSERT INTO items").WithArgs(uint64(1), "Товар", int32(5), int64(300)).
		WillReturnRows(pgxmock.NewRows([]string{"id"}).AddRow(uint64(1)))
	id, err := storage.UpsertItem(context.Background(), models.Item{ID: 1, Name: "Товар", Quantity: 5, Price: 300})
	if err != nil || id != 1 {
		t.Fatalf("UpsertItem: id=%d err=%v", id, err)
	}

	mock.ExpectQuery("SELECT id, name, qty, price").WithArgs(uint64(1)).
		WillReturnRows(pgxmock.NewRows([]string{"id", "name", "qty", "price"}).
			AddRow(uint64(1), "Товар", int32(5), int64(300)))
	item, err := storage.GetItem(context.Background(), 1)
	if err != nil || item.Name != "Товар" {
		t.Fatalf("GetItem: %+v err=%v", item, err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestInventoryStorageErrors(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatal(err)
	}
	defer mock.Close()
	storage := &InventoryStorage{db: mock}

	if _, _, err := storage.CheckAndReserve(context.Background(), 1, 1, 0); err == nil {
		t.Fatal("ожидалась ошибка quantity")
	}

	mock.ExpectBeginTx(pgx.TxOptions{}).WillReturnError(errors.New("begin failed"))
	if _, _, err := storage.CheckAndReserve(context.Background(), 1, 1, 2); err == nil {
		t.Fatal("ожидалась ошибка BeginTx")
	}

	mock.ExpectQuery("INSERT INTO items").WithArgs(uint64(1), "Товар", int32(5), int64(300)).
		WillReturnError(errors.New("upsert failed"))
	if _, err := storage.UpsertItem(context.Background(), models.Item{ID: 1, Name: "Товар", Quantity: 5, Price: 300}); err == nil {
		t.Fatal("ожидалась ошибка UpsertItem")
	}

	mock.ExpectQuery("SELECT id, name, qty, price").WithArgs(uint64(99)).
		WillReturnError(errors.New("not found"))
	if _, err := storage.GetItem(context.Background(), 99); err == nil {
		t.Fatal("ожидалась ошибка GetItem")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestInventoryStorageReserveSuccessAndNotEnough(t *testing.T) {
	t.Run("reserve", func(t *testing.T) {
		mock, err := pgxmock.NewPool()
		if err != nil {
			t.Fatal(err)
		}
		defer mock.Close()
		storage := &InventoryStorage{db: mock}

		mock.ExpectBeginTx(pgx.TxOptions{})
		mock.ExpectQuery("FOR UPDATE").WithArgs(uint64(1)).
			WillReturnRows(pgxmock.NewRows([]string{"id", "name", "qty", "price"}).
				AddRow(uint64(1), "Товар", int32(5), int64(300)))
		mock.ExpectExec("INSERT INTO processed_orders .* ON CONFLICT .* DO NOTHING").
			WithArgs(uint64(10), uint64(1), int32(2), int64(300)).
			WillReturnResult(pgxmock.NewResult("INSERT", 1))
		mock.ExpectExec("UPDATE items").WithArgs(int32(3), uint64(1)).
			WillReturnResult(pgxmock.NewResult("UPDATE", 1))
		mock.ExpectCommit()

		item, available, err := storage.CheckAndReserve(context.Background(), 10, 1, 2)
		if err != nil || !available || item.Quantity != 3 {
			t.Fatalf("reserve: %+v available=%v err=%v", item, available, err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("not enough", func(t *testing.T) {
		mock, err := pgxmock.NewPool()
		if err != nil {
			t.Fatal(err)
		}
		defer mock.Close()
		storage := &InventoryStorage{db: mock}

		mock.ExpectBeginTx(pgx.TxOptions{})
		mock.ExpectQuery("FOR UPDATE").WithArgs(uint64(1)).
			WillReturnRows(pgxmock.NewRows([]string{"id", "name", "qty", "price"}).
				AddRow(uint64(1), "Товар", int32(1), int64(300)))
		mock.ExpectExec("INSERT INTO processed_orders .* ON CONFLICT .* DO NOTHING").
			WithArgs(uint64(11), uint64(1), int32(2), int64(300)).
			WillReturnResult(pgxmock.NewResult("INSERT", 1))
		mock.ExpectRollback()

		item, available, err := storage.CheckAndReserve(context.Background(), 11, 1, 2)
		if !errors.Is(err, models.ErrNotEnoughStock) || available || item.Quantity != 1 {
			t.Fatalf("not enough: %+v available=%v err=%v", item, available, err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
	})
}
