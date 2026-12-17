package orderservice

import (
	"context"

	"github.com/insukuro/marketplace_v2/internal/models"
)

func (s *Service) Get(ctx context.Context, orderID uint64) (models.Order, error) {
	if orderID == 0 {
		return models.Order{}, ErrOrderNotFound
	}
	if !models.ValidID(orderID) {
		return models.Order{}, models.ValidationError("некорректный orderId")
	}
	return s.storage.Get(ctx, orderID)
}
