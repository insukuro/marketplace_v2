package orderconsumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/insukuro/marketplace_v2/internal/models"
)

const (
	salesGroup     = "inventory-sales"
	reconnectDelay = 3 * time.Second
)

type SalesStorage interface {
	RecordSale(context.Context, models.OrderCreated) error
}

type reader interface {
	FetchMessage(context.Context) (kafka.Message, error)
	CommitMessages(context.Context, ...kafka.Message) error
}

func Run(ctx context.Context, broker, topic string, storage SalesStorage) {
	config := kafka.ReaderConfig{
		Brokers:     []string{broker},
		Topic:       topic,
		GroupID:     salesGroup,
		StartOffset: kafka.FirstOffset,
	}
	for ctx.Err() == nil {
		source := kafka.NewReader(config)
		err := consume(ctx, source, storage)
		source.Close()
		if ctx.Err() != nil {
			return
		}
		log.Printf("Kafka %s: %v. Повтор через %s", topic, err, reconnectDelay)
		select {
		case <-ctx.Done():
			return
		case <-time.After(reconnectDelay):
		}
	}
}

func consume(ctx context.Context, source reader, storage SalesStorage) error {
	for {
		message, err := source.FetchMessage(ctx)
		if err != nil {
			return err
		}
		if err := recordSale(ctx, storage, message); err != nil {
			return err
		}
		if err := source.CommitMessages(ctx, message); err != nil {
			return fmt.Errorf("подтверждение сообщения: %w", err)
		}
	}
}

func recordSale(ctx context.Context, storage SalesStorage, message kafka.Message) error {
	var event models.OrderCreated
	if err := json.Unmarshal(message.Value, &event); err != nil ||
		!models.ValidID(event.OrderID) || models.ValidateQuantity(event.ItemID, event.Quantity) != nil || event.Total < 0 {
		log.Printf("Пропущено некорректное событие %s partition=%d offset=%d", message.Topic, message.Partition, message.Offset)
		return nil
	}
	if err := storage.RecordSale(ctx, event); err != nil {
		return fmt.Errorf("запись продажи по заказу %d: %w", event.OrderID, err)
	}
	return nil
}
