package orderproducer

import (
	"context"
	"errors"
	"testing"
)

func TestKafkaPublisherPublishAndClose(t *testing.T) {
	publisher := NewKafkaPublisher([]string{"127.0.0.1:1"}, "order.created")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := publisher.Publish(ctx, []byte("1"), []byte(`{"order_id":1}`)); !errors.Is(err, context.Canceled) {
		t.Fatalf("Publish error = %v, want context.Canceled", err)
	}
	if err := publisher.Close(); err != nil {
		t.Fatalf("Close error = %v", err)
	}
}
