package cache

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/insukuro/marketplace_v2/internal/models"
	"github.com/redis/go-redis/v9"
)

const itemTTL = time.Minute

type Items struct {
	client *redis.Client
}

func NewItems(addr string) *Items {
	return &Items{client: redis.NewClient(&redis.Options{
		Addr:                  addr,
		MaxRetries:            -1,
		DialTimeout:           200 * time.Millisecond,
		ReadTimeout:           200 * time.Millisecond,
		WriteTimeout:          200 * time.Millisecond,
		ContextTimeoutEnabled: true,
	})}
}

func (c *Items) Close() error { return c.client.Close() }

func itemKey(id uint64) string {
	return "inventory:item:" + strconv.FormatUint(id, 10)
}

func (c *Items) Get(ctx context.Context, id uint64) (models.Item, bool) {
	var item models.Item
	data, err := c.client.Get(ctx, itemKey(id)).Bytes()
	if err != nil || json.Unmarshal(data, &item) != nil || item.ID != id {
		return models.Item{}, false
	}
	return item, true
}

func (c *Items) Set(ctx context.Context, item models.Item) {
	data, err := json.Marshal(item)
	if err == nil {
		// Ошибка кэша не должна прерывать чтение из PostgreSQL.
		_ = c.client.Set(ctx, itemKey(item.ID), data, itemTTL).Err()
	}
}

func (c *Items) Delete(ctx context.Context, id uint64) {
	_ = c.client.Del(ctx, itemKey(id)).Err()
}
