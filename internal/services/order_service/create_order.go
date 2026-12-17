package orderservice

import (
	"context"

	"github.com/insukuro/marketplace_v2/internal/models"
)

func (s *Service) Create(ctx context.Context, userID, itemID uint64, quantity int32) (models.Order, error) {
	if !models.ValidID(userID) {
		return models.Order{}, models.ValidationError("некорректный userId")
	}
	if err := models.ValidateQuantity(itemID, quantity); err != nil {
		return models.Order{}, err
	}

	order, err := s.storage.Create(ctx, models.Order{
		UserID:   userID,
		ItemID:   itemID,
		Quantity: quantity,
		Status:   models.OrderPending,
	})
	if err != nil {
		return models.Order{}, err
	}

	total, err := s.reserve(ctx, order)
	if err != nil {
		return models.Order{}, err
	}
	if err := s.storage.Confirm(ctx, order.ID, total); err != nil {
		return models.Order{}, err
	}
	order.Total = total
	order.Status = models.OrderConfirmed

	if err := s.publishOrderCreated(ctx, order); err != nil {
		return models.Order{}, err
	}
	return order, nil
}

func (s *Service) reserve(ctx context.Context, order models.Order) (int64, error) {
	price, available, err := s.inventory.CheckAndReserve(ctx, order.ID, order.ItemID, order.Quantity)
	if err != nil {
		return 0, err
	}
	if !available {
		return 0, ErrStockUnavailable
	}
	return models.OrderTotal(price, order.Quantity)
}
