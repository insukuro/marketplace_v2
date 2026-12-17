package config

import (
	"os"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	path := t.TempDir() + "/config.yaml"
	data := []byte(`
database:
  host: postgres
  port: 5432
  username: admin
  password: admin
  name: marketplace
kafka:
  host: kafka
  port: 9094
  order_created_topic: order.created
order_service:
  httpAddr: ":8080"
  grpcAddr: ":50052"
  inventoryGrpcAddr: "inventory:50051"
inventory_service:
  httpAddr: ":8081"
  grpcAddr: ":50051"
`)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Database.Host != "postgres" || cfg.Kafka.Port != 9094 || cfg.Kafka.OrderCreatedTopic != "order.created" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	if cfg.OrderServiceSettings.InventoryGRPCAddr != "inventory:50051" {
		t.Fatalf("unexpected order settings: %+v", cfg.OrderServiceSettings)
	}
}

func TestLoadConfigErrors(t *testing.T) {
	if _, err := LoadConfig(t.TempDir() + "/missing.yaml"); err == nil {
		t.Fatal("ожидалась ошибка отсутствующего файла")
	}
	path := t.TempDir() + "/bad.yaml"
	if err := os.WriteFile(path, []byte("database: ["), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadConfig(path); err == nil {
		t.Fatal("ожидалась ошибка некорректного YAML")
	}
}
