package inventoryclient

import (
	"context"

	inventorypb "github.com/insukuro/marketplace_v2/internal/pb/inventory"
	"google.golang.org/grpc"
)

type InventoryClient struct {
	client inventorypb.InventoryServiceClient
}

func NewInventoryClient(client inventorypb.InventoryServiceClient) *InventoryClient {
	return &InventoryClient{client: client}
}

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
