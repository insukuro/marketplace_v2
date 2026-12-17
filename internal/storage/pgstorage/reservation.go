package pgstorage

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/insukuro/marketplace_v2/internal/models"
)

func (s *InventoryStorage) CheckAndReserve(ctx context.Context, orderID, itemID uint64, quantity int32) (models.Item, bool, error) {
	if err := models.ValidateQuantity(itemID, quantity); err != nil {
		return models.Item{}, false, err
	}
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return models.Item{}, false, err
	}
	defer tx.Rollback(ctx)

	item, err := scanItem(tx.QueryRow(ctx, selectItem+" FOR UPDATE", itemID))
	if err != nil {
		return models.Item{}, false, err
	}

	// Списывать товар может только транзакция, первой записавшая order_id.
	const insert = `
        INSERT INTO processed_orders (order_id, item_id, qty, price, applied)
        VALUES ($1, $2, $3, $4, TRUE)
        ON CONFLICT (order_id) DO NOTHING`
	result, err := tx.Exec(ctx, insert, orderID, itemID, quantity, item.Price)
	if err != nil {
		return models.Item{}, false, err
	}
	if result.RowsAffected() == 0 {
		return previousReservation(ctx, tx, orderID, item, quantity)
	}
	if item.Quantity < quantity {
		return item, false, models.ErrNotEnoughStock
	}
	if _, err := models.OrderTotal(item.Price, quantity); err != nil {
		return models.Item{}, false, err
	}

	item.Quantity -= quantity
	if _, err := tx.Exec(ctx, "UPDATE items SET qty = $1 WHERE id = $2", item.Quantity, itemID); err != nil {
		return models.Item{}, false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return models.Item{}, false, err
	}
	return item, true, nil
}

func previousReservation(ctx context.Context, tx pgx.Tx, orderID uint64, item models.Item, quantity int32) (models.Item, bool, error) {
	// В старых записях сохранён только флаг applied.
	const query = `
        SELECT applied, COALESCE(item_id, $2), COALESCE(qty, $3), COALESCE(price, $4)
        FROM processed_orders WHERE order_id = $1`
	var applied bool
	var itemID uint64
	var reserved int32
	err := tx.QueryRow(ctx, query, orderID, item.ID, quantity, item.Price).Scan(&applied, &itemID, &reserved, &item.Price)
	if err != nil {
		return models.Item{}, false, err
	}
	if itemID != item.ID || reserved != quantity {
		return models.Item{}, false, models.ErrReservationConflict
	}
	return item, applied, nil
}
