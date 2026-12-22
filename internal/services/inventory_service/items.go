package inventoryservice

import (
	"context"
	"strings"

	"github.com/insukuro/marketplace_v2/internal/models"
)

func (s *Service) UpsertItem(ctx context.Context, item models.Item) (uint64, error) {
	item.Name = strings.TrimSpace(item.Name)
	if err := validateItem(item); err != nil {
		return 0, err
	}
	id, err := s.storage.UpsertItem(ctx, item)
	if err == nil && s.cache != nil {
		s.cache.Delete(ctx, item.ID)
	}
	return id, err
}

func validateItem(item models.Item) error {
	if err := models.ValidateItemID(item.ID); err != nil {
		return err
	}
	if item.Name == "" {
		return models.ValidationError("укажите название товара")
	}
	if item.Quantity < 0 {
		return models.ValidationError("остаток не может быть отрицательным")
	}
	if item.Price < 0 {
		return models.ValidationError("цена не может быть отрицательной")
	}
	return nil
}

func (s *Service) GetItem(ctx context.Context, itemID uint64) (models.Item, error) {
	if err := models.ValidateItemID(itemID); err != nil {
		return models.Item{}, err
	}
	if s.cache != nil {
		if item, ok := s.cache.Get(ctx, itemID); ok {
			return item, nil
		}
	}
	item, err := s.storage.GetItem(ctx, itemID)
	if err == nil && s.cache != nil {
		s.cache.Set(ctx, item)
	}
	return item, err
}
