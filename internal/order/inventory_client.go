package order

import (
	"context"

	inventorypb "github.com/Domenick1991/marketplace_v2/internal/pb/inventory"
	"google.golang.org/grpc"
)

// InventoryClient переводит gRPC-вызов остатков в интерфейс заказа.
type InventoryClient struct {
	client inventorypb.InventoryServiceClient
}

// NewInventoryClient создаёт клиент InventoryService.
func NewInventoryClient(client inventorypb.InventoryServiceClient) *InventoryClient {
	return &InventoryClient{client: client}
}

// CheckAndReserve вызывает InventoryService и возвращает цену и доступность.
func (c *InventoryClient) CheckAndReserve(ctx context.Context, orderID, itemID uint64, quantity int32) (int64, bool, error) {
	response, err := c.client.CheckStock(ctx, &inventorypb.CheckStockRequest{
		ItemId:   itemID,
		Quantity: quantity,
		OrderId:  orderID,
	}, grpc.WaitForReady(true))
	if err != nil {
		return 0, false, err
	}

	return response.Price, response.Available, nil
}
