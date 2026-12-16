package orderconsumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"time"

	"github.com/insukuro/marketplace_v2/internal/models"
	"github.com/segmentio/kafka-go"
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
		GroupID:     "inventory-sales",
		StartOffset: kafka.FirstOffset,
	}
	for ctx.Err() == nil {
		source := kafka.NewReader(config)
		err := consume(ctx, source, storage)
		source.Close()
		if ctx.Err() != nil {
			return
		}
		log.Printf("Kafka %s: %v; переподключение через 3 с", topic, err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(3 * time.Second):
		}
	}
}

func consume(ctx context.Context, source reader, storage SalesStorage) error {
	for {
		message, err := source.FetchMessage(ctx)
		if err != nil {
			return err
		}
		var event models.OrderCreated
		if err := json.Unmarshal(message.Value, &event); err != nil ||
			event.OrderID == 0 || event.OrderID > math.MaxInt64 ||
			event.ItemID == 0 || event.ItemID > math.MaxInt64 ||
			event.Quantity <= 0 || event.Total < 0 {
			log.Printf("Пропущено некорректное событие %s partition=%d offset=%d", message.Topic, message.Partition, message.Offset)
		} else {
			if err := storage.RecordSale(ctx, event); err != nil {
				return fmt.Errorf("запись продажи по заказу %d: %w", event.OrderID, err)
			}
			log.Printf("Обработан заказ %d: товар %d, количество %d, сумма %d", event.OrderID, event.ItemID, event.Quantity, event.Total)
		}
		if err := source.CommitMessages(ctx, message); err != nil {
			return fmt.Errorf("подтверждение сообщения: %w", err)
		}
	}
}
