package orderconsumer

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/segmentio/kafka-go"

	"github.com/insukuro/marketplace_v2/internal/models"
)

type testReader struct {
	messages  []kafka.Message
	committed []kafka.Message
	commitErr error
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
	if source.commitErr != nil {
		return source.commitErr
	}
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
	for i := 0; i < 3; i++ {
		message, err := source.FetchMessage(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if err := processMessage(context.Background(), source, storage, message); err != nil {
			t.Fatal(err)
		}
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
	fetched, err := source.FetchMessage(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	err = processMessage(context.Background(), source, storage, fetched)
	if !errors.Is(err, storage.err) || len(source.committed) != 0 || len(source.messages) != 1 {
		t.Fatalf("err=%v committed=%v remaining=%v", err, source.committed, source.messages)
	}
}

func TestConsumeSkipsInvalidEventsAndCommitsThem(t *testing.T) {
	source := &testReader{messages: []kafka.Message{
		{Offset: 1, Value: []byte("not json")},
		{Offset: 2, Value: []byte(`{"order_id":0,"item_id":1,"quantity":1,"total":1}`)},
		{Offset: 3, Value: []byte(`{"order_id":9223372036854775808,"item_id":1,"quantity":1,"total":1}`)},
		{Offset: 4, Value: []byte(`{"order_id":1,"item_id":0,"quantity":1,"total":1}`)},
		{Offset: 5, Value: []byte(`{"order_id":1,"item_id":9223372036854775808,"quantity":1,"total":1}`)},
		{Offset: 6, Value: []byte(`{"order_id":1,"item_id":1,"quantity":0,"total":1}`)},
		{Offset: 7, Value: []byte(`{"order_id":1,"item_id":1,"quantity":1,"total":-1}`)},
	}}
	storage := &testStorage{}

	for i := 0; i < 7; i++ {
		message, err := source.FetchMessage(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if err := processMessage(context.Background(), source, storage, message); err != nil {
			t.Fatal(err)
		}
	}
	if len(storage.sales) != 0 || len(source.committed) != 7 {
		t.Fatalf("sales=%v committed=%v", storage.sales, source.committed)
	}
}

func TestCommitFailureIsReturned(t *testing.T) {
	commitErr := errors.New("commit failed")
	source := &testReader{
		messages:  []kafka.Message{{Value: []byte(`{"order_id":1,"item_id":2,"quantity":1,"total":100}`)}},
		commitErr: commitErr,
	}
	storage := &testStorage{}

	err := processMessage(context.Background(), source, storage, source.messages[0])
	if !errors.Is(err, commitErr) || len(storage.sales) != 1 || len(source.committed) != 0 {
		t.Fatalf("err=%v sales=%v committed=%v", err, storage.sales, source.committed)
	}
}
