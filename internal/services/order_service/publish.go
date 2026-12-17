package orderservice

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/insukuro/marketplace_v2/internal/models"
)

func (s *Service) publishOrderCreated(ctx context.Context, order models.Order) error {
	event := models.OrderCreated{
		OrderID:  order.ID,
		ItemID:   order.ItemID,
		Quantity: order.Quantity,
		Total:    order.Total,
	}
	value, err := json.Marshal(event)
	if err != nil {
		return err
	}
	key := strconv.FormatUint(order.ID, 10)
	return s.publisher.Publish(ctx, []byte(key), value)
}
