package orderconsumer

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/insukuro/marketplace_v2/internal/models"
	"github.com/segmentio/kafka-go"
)

type testReader struct {
	messages  []kafka.Message
	committed []kafka.Message
}

func (source *testReader) FetchMessage(context.Context) (kafka.Message, error) {
	if len(source.messages) == 0 {
		return kafka.Message{}, io.EOF
	}
	message := source.messages[0]
	source.messages = source.messages[1:]
	return message, nil
}

func (source *testReader) CommitMessages(ctx context.Context, messages ...kafka.Message) error {
	source.committed = append(source.committed, messages...)
	return nil
}

type testStorage struct {
	sales []models.OrderCreated
	err   error
}

func (storage *testStorage) RecordSale(ctx context.Context, event models.OrderCreated) error {
	if storage.err != nil {
		return storage.err
	}
	storage.sales = append(storage.sales, event)
	return nil
}

func TestConsume(t *testing.T) {
	source := &testReader{messages: []kafka.Message{
		{Offset: 1, Value: []byte("bad json")},
		{Offset: 2, Value: []byte(`{"order_id":1}`)},
		{Offset: 3, Value: []byte(`{"order_id":7,"item_id":2,"quantity":3,"total":9000}`)},
	}}
	storage := &testStorage{}
	if err := consume(context.Background(), source, storage); !errors.Is(err, io.EOF) {
		t.Fatal(err)
	}
	want := models.OrderCreated{OrderID: 7, ItemID: 2, Quantity: 3, Total: 9000}
	if len(storage.sales) != 1 || storage.sales[0] != want || len(source.committed) != 3 {
		t.Fatalf("sales=%v committed=%v", storage.sales, source.committed)
	}
}

func TestStorageFailureStopsBeforeCommit(t *testing.T) {
	message := kafka.Message{Value: []byte(`{"order_id":7,"item_id":2,"quantity":3,"total":9000}`)}
	source := &testReader{messages: []kafka.Message{message, message}}
	storage := &testStorage{err: errors.New("db unavailable")}
	err := consume(context.Background(), source, storage)
	if !errors.Is(err, storage.err) || len(source.committed) != 0 || len(source.messages) != 1 {
		t.Fatalf("err=%v committed=%v remaining=%v", err, source.committed, source.messages)
	}
}
