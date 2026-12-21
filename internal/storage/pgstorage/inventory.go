package pgstorage

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/insukuro/marketplace_v2/internal/models"
)

type InventoryStorage struct {
	db inventoryDatabase
}

type inventoryDatabase interface {
	database
	BeginTx(ctx context.Context, txOptions pgx.TxOptions) (pgx.Tx, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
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
		ALTER TABLE processed_orders
			ADD COLUMN IF NOT EXISTS item_id BIGINT,
			ADD COLUMN IF NOT EXISTS qty INT,
			ADD COLUMN IF NOT EXISTS price BIGINT;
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

const selectItem = `SELECT id, name, qty, price FROM items WHERE id = $1`

func (s *InventoryStorage) GetItem(ctx context.Context, itemID uint64) (models.Item, error) {
	return scanItem(s.db.QueryRow(ctx, selectItem, itemID))
}

func scanItem(row pgx.Row) (models.Item, error) {
	var item models.Item
	err := row.Scan(&item.ID, &item.Name, &item.Quantity, &item.Price)
	return item, err
}

func (s *InventoryStorage) CountItems(ctx context.Context) (int64, error) {
	const query = `SELECT COUNT(*) FROM items`

	var count int64

	row := s.db.QueryRow(ctx, query)
	err := row.Scan(&count)

	if err != nil {
		return 0, err
	}

	return count, nil
}

func (s *InventoryStorage) ListItems(
	ctx context.Context,
	limit, offset int32,
) ([]models.Item, int64, error) {

	total, err := s.CountItems(ctx)
	if err != nil {
		return nil, 0, err
	}

	const listItems = `SELECT id, name, qty, price FROM items ORDER BY id LIMIT $1 OFFSET $2;`

	rows, err := s.db.Query(ctx, listItems, limit, offset)

	items := make([]models.Item, 0, limit)

	for rows.Next() {
		item, err := scanItem(rows)
		if err != nil {
			return nil, 0, err
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return items, total, nil
}
