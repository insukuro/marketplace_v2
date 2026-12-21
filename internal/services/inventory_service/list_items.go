package inventoryservice

import (
	"context"

	"github.com/insukuro/marketplace_v2/internal/models"
)

func (s *Service) ListItems(
	ctx context.Context,
	limit, offset int32,
) ([]models.Item, int64, error) {

	if limit == 0 {
		limit = 20
	}

	if offset < 0 {
		return nil, 0, models.ValidationError(
			"offset не может быть отрицательным",
		)
	}

	if limit < 0 || limit > 100 {
		return nil, 0, models.ValidationError(
			"limit должен быть в диапазоне от 1 до 100",
		)
	}

	return s.storage.ListItems(ctx, limit, offset)
}
