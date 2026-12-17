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
	maxAttempts    = 3
)

type SalesStorage interface {
	RecordSale(context.Context, models.OrderCreated) error
}

type reader interface {
	FetchMessage(context.Context) (kafka.Message, error)
	CommitMessages(context.Context, ...kafka.Message) error
}

func Run(ctx context.Context, broker, topic string, storage SalesStorage) error {
	config := kafka.ReaderConfig{
		Brokers:     []string{broker},
		Topic:       topic,
		GroupID:     salesGroup,
		StartOffset: kafka.FirstOffset,
	}
	source := kafka.NewReader(config)
	defer source.Close()

	consecutiveFetchErrors := 0

	for ctx.Err() == nil {
		message, err := source.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			consecutiveFetchErrors++
			log.Printf("Kafka %s: чтение: %v", topic, err)
			if consecutiveFetchErrors >= maxAttempts {
				return fmt.Errorf("Kafka %s: чтение не восстановлено после %d попыток: %w", topic, maxAttempts, err)
			}
			waitReconnect(ctx)
			continue
		}
		consecutiveFetchErrors = 0

		for attempt := 1; attempt <= maxAttempts; attempt++ {
			err := processMessage(ctx, source, storage, message)
			if err == nil {
				break
			}
			if ctx.Err() != nil {
				return nil
			}
			log.Printf("Kafka %s: обработка (попытка %d/%d): %v", topic, attempt, maxAttempts, err)
			if attempt == maxAttempts {
				return fmt.Errorf("Kafka %s: обработка не восстановлена после %d попыток: %w", topic, maxAttempts, err)
			}
			waitReconnect(ctx)
		}
	}
	return nil
}

func waitReconnect(ctx context.Context) {
	timer := time.NewTimer(reconnectDelay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
	case <-timer.C:
	}
}

func processMessage(ctx context.Context, source reader, storage SalesStorage, message kafka.Message) error {
	if err := recordSale(ctx, storage, message); err != nil {
		return err
	}
	if err := source.CommitMessages(ctx, message); err != nil {
		return fmt.Errorf("подтверждение сообщения: %w", err)
	}
	return nil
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
