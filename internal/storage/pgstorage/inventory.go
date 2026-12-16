package pgstorage

import (
	"context"
	"errors"
	"fmt"

	"github.com/insukuro/marketplace_v2/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type InventoryStorage struct {
	db inventoryDatabase
}

type inventoryDatabase interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	BeginTx(ctx context.Context, txOptions pgx.TxOptions) (pgx.Tx, error)
}

func NewInventoryStorage(db *pgxpool.Pool) (*InventoryStorage, error) {
	storage := &InventoryStorage{db: db}
	if err := storage.initTables(context.Background()); err != nil {
		return nil, err
	}

	return storage, nil
}

func (s *InventoryStorage) initTables(ctx context.Context) error {
	const query = `
		CREATE TABLE IF NOT EXISTS items (
			id BIGINT PRIMARY KEY,
			name TEXT NOT NULL,
			qty INT NOT NULL CHECK (qty >= 0),
			price BIGINT NOT NULL CHECK (price >= 0)
		);
		CREATE TABLE IF NOT EXISTS processed_orders (
			order_id BIGINT PRIMARY KEY,
			applied BOOLEAN NOT NULL DEFAULT FALSE
		);
		CREATE TABLE IF NOT EXISTS order_sales (
			order_id BIGINT PRIMARY KEY,
			item_id BIGINT NOT NULL,
			qty INT NOT NULL,
			total BIGINT NOT NULL
		);
		CREATE INDEX IF NOT EXISTS order_sales_item_idx ON order_sales (item_id);`

	_, err := s.db.Exec(ctx, query)
	return err
}

func (s *InventoryStorage) UpsertItem(ctx context.Context, item models.Item) (uint64, error) {
	const query = `
		INSERT INTO items (id, name, qty, price)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE
		SET name = EXCLUDED.name, qty = EXCLUDED.qty, price = EXCLUDED.price
		RETURNING id`

	var id uint64
	err := s.db.QueryRow(ctx, query, item.ID, item.Name, item.Quantity, item.Price).Scan(&id)
	if err != nil {
		return 0, err
	}

	return id, nil
}

func (s *InventoryStorage) GetItem(ctx context.Context, itemID uint64) (models.Item, error) {
	const query = `SELECT id, name, qty, price FROM items WHERE id = $1`

	var item models.Item
	err := s.db.QueryRow(ctx, query, itemID).Scan(&item.ID, &item.Name, &item.Quantity, &item.Price)
	if err != nil {
		return models.Item{}, err
	}

	return item, nil
}

func (s *InventoryStorage) CheckAndReserve(ctx context.Context, orderID, itemID uint64, quantity int32) (models.Item, bool, error) {
	if quantity <= 0 {
		return models.Item{}, false, errors.New("количество должно быть положительным")
	}

	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return models.Item{}, false, err
	}
	defer tx.Rollback(ctx)

	// Повторная обработка одного заказа не списывает остаток второй раз.
	var existingApplied bool
	err = tx.QueryRow(ctx, `SELECT applied FROM processed_orders WHERE order_id = $1`, orderID).Scan(&existingApplied)
	if err == nil {
		var item models.Item
		getErr := tx.QueryRow(ctx, `SELECT id, name, qty, price FROM items WHERE id = $1`, itemID).
			Scan(&item.ID, &item.Name, &item.Quantity, &item.Price)
		if getErr != nil {
			return models.Item{}, false, getErr
		}
		return item, existingApplied, nil
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		return models.Item{}, false, err
	}

	var item models.Item
	err = tx.QueryRow(ctx, `
		SELECT id, name, qty, price
		FROM items
		WHERE id = $1
		FOR UPDATE`, itemID).Scan(&item.ID, &item.Name, &item.Quantity, &item.Price)
	if err != nil {
		return models.Item{}, false, err
	}

	if item.Quantity < quantity {
		return item, false, models.ErrNotEnoughStock
	}

	item.Quantity -= quantity
	_, err = tx.Exec(ctx, `UPDATE items SET qty = $1 WHERE id = $2`, item.Quantity, item.ID)
	if err != nil {
		return models.Item{}, false, err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO processed_orders (order_id, applied)
		VALUES ($1, TRUE)
		ON CONFLICT (order_id) DO UPDATE SET applied = TRUE`, orderID)
	if err != nil {
		return models.Item{}, false, fmt.Errorf("сохранить обработанный заказ: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return models.Item{}, false, err
	}

	return item, true, nil
}
