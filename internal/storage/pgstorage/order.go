package pgstorage

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/insukuro/marketplace_v2/internal/models"
)

type OrderStorage struct {
	db database
}

type database interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func NewOrderStorage(db *pgxpool.Pool) (*OrderStorage, error) {
	storage := &OrderStorage{db: db}
	if err := storage.initTable(context.Background()); err != nil {
		return nil, err
	}

	return storage, nil
}

func (s *OrderStorage) initTable(ctx context.Context) error {
	const query = `
		CREATE TABLE IF NOT EXISTS orders (
			id BIGSERIAL PRIMARY KEY,
			user_id BIGINT NOT NULL,
			item_id BIGINT NOT NULL,
			qty INT NOT NULL CHECK (qty > 0),
			total BIGINT NOT NULL,
			status TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);`

	_, err := s.db.Exec(ctx, query)
	return err
}

func (s *OrderStorage) Create(ctx context.Context, order models.Order) (models.Order, error) {
	const query = `
		INSERT INTO orders (user_id, item_id, qty, total, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at`

	err := s.db.QueryRow(
		ctx,
		query,
		order.UserID,
		order.ItemID,
		order.Quantity,
		order.Total,
		order.Status,
	).Scan(&order.ID, &order.CreatedAt)
	if err != nil {
		return models.Order{}, err
	}

	return order, nil
}

func (s *OrderStorage) Get(ctx context.Context, orderID uint64) (models.Order, error) {
	const query = `
		SELECT id, user_id, item_id, qty, total, status
		FROM orders
		WHERE id = $1`

	var order models.Order
	err := s.db.QueryRow(ctx, query, orderID).Scan(
		&order.ID,
		&order.UserID,
		&order.ItemID,
		&order.Quantity,
		&order.Total,
		&order.Status,
	)
	if err != nil {
		return models.Order{}, err
	}

	return order, nil
}

func (s *OrderStorage) Confirm(ctx context.Context, orderID uint64, total int64) error {
	const query = `UPDATE orders SET total = $1, status = $3 WHERE id = $2`

	_, err := s.db.Exec(ctx, query, total, orderID, models.OrderConfirmed)
	return err
}
