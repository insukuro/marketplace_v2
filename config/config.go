package config

import (
	"fmt"
	"net"
	"os"
	"strconv"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	Database                 DatabaseConfig           `yaml:"database"`
	Kafka                    KafkaConfig              `yaml:"kafka"`
	OrderServiceSettings     OrderServiceSettings     `yaml:"order_service"`
	InventoryServiceSettings InventoryServiceSettings `yaml:"inventory_service"`
}

type OrderServiceSettings struct {
	HTTPAddr          string `yaml:"httpAddr"`
	GRPCAddr          string `yaml:"grpcAddr"`
	InventoryGRPCAddr string `yaml:"inventoryGrpcAddr"`
}

type InventoryServiceSettings struct {
	HTTPAddr string `yaml:"httpAddr"`
	GRPCAddr string `yaml:"grpcAddr"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	DBName   string `yaml:"name"`
	SSLMode  string `yaml:"ssl_mode"`
}

type KafkaConfig struct {
	Host              string `yaml:"host"`
	Port              int    `yaml:"port"`
	OrderCreatedTopic string `yaml:"order_created_topic"`
}

func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal YAML: %w", err)
	}

	return &config, nil
}

func (cfg KafkaConfig) Address() string {
	return net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
}
