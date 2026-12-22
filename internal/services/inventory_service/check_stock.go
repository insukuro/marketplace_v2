package inventoryservice

import (
	"context"

	"github.com/insukuro/marketplace_v2/internal/models"
)

func (s *Service) CheckAndReserve(ctx context.Context, orderID, itemID uint64, quantity int32) (models.Item, bool, error) {
	if err := models.ValidateQuantity(itemID, quantity); err != nil {
		return models.Item{}, false, err
	}

	if orderID == 0 {
		item, err := s.storage.GetItem(ctx, itemID)
		return item, err == nil && item.Quantity >= quantity, err
	}
	if !models.ValidID(orderID) {
		return models.Item{}, false, models.ValidationError("некорректный orderId")
	}
	item, reserved, err := s.storage.CheckAndReserve(ctx, orderID, itemID, quantity)
	if err == nil && reserved && s.cache != nil {
		s.cache.Delete(ctx, itemID)
	}
	return item, reserved, err
}
