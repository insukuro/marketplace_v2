package pgstorage

import (
	"context"
	"errors"
	"testing"
	"time"

	pgxmock "github.com/pashagolub/pgxmock/v4"

	"github.com/insukuro/marketplace_v2/internal/models"
)

func TestOrderStorageMethods(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatal(err)
	}
	defer mock.Close()
	storage := &OrderStorage{db: mock}

	mock.ExpectExec("CREATE TABLE IF NOT EXISTS orders").WillReturnResult(pgxmock.NewResult("CREATE", 0))
	if err := storage.initTable(context.Background()); err != nil {
		t.Fatal(err)
	}

	createdAt := time.Now().UTC()
	mock.ExpectQuery("INSERT INTO orders").WithArgs(uint64(2), uint64(3), int32(4), int64(1000), "confirmed").
		WillReturnRows(pgxmock.NewRows([]string{"id", "created_at"}).AddRow(uint64(1), createdAt))
	created, err := storage.Create(context.Background(), models.Order{
		UserID: 2, ItemID: 3, Quantity: 4, Total: 1000, Status: "confirmed",
	})
	if err != nil || created.ID != 1 || !created.CreatedAt.Equal(createdAt) {
		t.Fatalf("Create: %+v err=%v", created, err)
	}

	mock.ExpectQuery("SELECT id, user_id, item_id, qty, total, status").WithArgs(uint64(1)).
		WillReturnRows(pgxmock.NewRows([]string{"id", "user_id", "item_id", "qty", "total", "status"}).
			AddRow(uint64(1), uint64(2), uint64(3), int32(4), int64(1000), "confirmed"))
	got, err := storage.Get(context.Background(), 1)
	if err != nil || got.Status != "confirmed" {
		t.Fatalf("Get: %+v err=%v", got, err)
	}

	mock.ExpectExec("UPDATE orders").WithArgs(int64(1200), uint64(1), models.OrderConfirmed).
		WillReturnResult(pgxmock.NewResult("UPDATE", 1))
	if err := storage.Confirm(context.Background(), 1, 1200); err != nil {
		t.Fatal(err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestOrderStorageErrors(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatal(err)
	}
	defer mock.Close()
	storage := &OrderStorage{db: mock}

	mock.ExpectQuery("INSERT INTO orders").WithArgs(
		uint64(0), uint64(0), int32(0), int64(0), "",
	).WillReturnError(errors.New("create failed"))
	if _, err := storage.Create(context.Background(), models.Order{}); err == nil {
		t.Fatal("ожидалась ошибка Create")
	}

	mock.ExpectQuery("SELECT id, user_id").WithArgs(uint64(99)).
		WillReturnError(errors.New("not found"))
	if _, err := storage.Get(context.Background(), 99); err == nil {
		t.Fatal("ожидалась ошибка Get")
	}

	mock.ExpectExec("UPDATE orders").WithArgs(int64(100), uint64(1), models.OrderConfirmed).
		WillReturnError(errors.New("confirm failed"))
	if err := storage.Confirm(context.Background(), 1, 100); err == nil {
		t.Fatal("ожидалась ошибка Confirm")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
