package pgstorage

import (
	"context"

	"github.com/insukuro/marketplace_v2/internal/models"
)

func (s *InventoryStorage) RecordSale(ctx context.Context, event models.OrderCreated) error {
	const query = `
		INSERT INTO order_sales (order_id, item_id, qty, total)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (order_id) DO NOTHING`
	_, err := s.db.Exec(ctx, query, event.OrderID, event.ItemID, event.Quantity, event.Total)
	return err
}

func (s *InventoryStorage) GetSales(ctx context.Context, itemID uint64) (models.Sales, error) {
	const query = `
		SELECT COUNT(*), COALESCE(SUM(qty), 0), COALESCE(SUM(total), 0)::bigint
		FROM order_sales WHERE item_id = $1`
	var sales models.Sales
	err := s.db.QueryRow(ctx, query, itemID).Scan(&sales.Orders, &sales.Quantity, &sales.Revenue)
	return sales, err
}
