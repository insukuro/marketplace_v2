package order

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage struct {
	db orderDatabase
}

type orderDatabase interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Close()
}

// NewStorage создаёт пул PostgreSQL и таблицу заказов.
func NewStorage(connectionString string) (*Storage, error) {
	config, err := pgxpool.ParseConfig(connectionString)
	if err != nil {
		return nil, err
	}

	db, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, err
	}

	storage := &Storage{db: db}
	if err := storage.initTable(context.Background()); err != nil {
		db.Close()
		return nil, err
	}

	return storage, nil
}

func (s *Storage) initTable(ctx context.Context) error {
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

// Create сохраняет подтверждённый заказ.
func (s *Storage) Create(ctx context.Context, order Order) (Order, error) {
	const query = `
		INSERT INTO orders (user_id, item_id, qty, total, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at`

	var createdAt string
	err := s.db.QueryRow(
		ctx,
		query,
		order.UserID,
		order.ItemID,
		order.Quantity,
		order.Total,
		order.Status,
	).Scan(&order.ID, &createdAt)
	if err != nil {
		return Order{}, err
	}

	order.CreatedAt = createdAt
	return order, nil
}

// Get читает заказ по идентификатору.
func (s *Storage) Get(ctx context.Context, orderID uint64) (Order, error) {
	const query = `
		SELECT id, user_id, item_id, qty, total, status
		FROM orders
		WHERE id = $1`

	var order Order
	err := s.db.QueryRow(ctx, query, orderID).Scan(
		&order.ID,
		&order.UserID,
		&order.ItemID,
		&order.Quantity,
		&order.Total,
		&order.Status,
	)
	if err != nil {
		return Order{}, err
	}

	return order, nil
}

// Confirm сохраняет итоговую сумму и подтверждённый статус заказа.
func (s *Storage) Confirm(ctx context.Context, orderID uint64, total int64) error {
	const query = `UPDATE orders SET total = $1, status = 'confirmed' WHERE id = $2`

	_, err := s.db.Exec(ctx, query, total, orderID)
	return err
}

var ErrOrderNotFound = errors.New("заказ не найден")
