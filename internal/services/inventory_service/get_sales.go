package inventoryservice

import (
	"context"

	"github.com/insukuro/marketplace_v2/internal/models"
)

func (s *Service) GetSales(ctx context.Context, itemID uint64) (models.Sales, error) {
	if err := models.ValidateItemID(itemID); err != nil {
		return models.Sales{}, err
	}
	return s.storage.GetSales(ctx, itemID)
}
