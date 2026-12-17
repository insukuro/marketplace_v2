package inventoryclient

import (
	"context"
	"time"

	"google.golang.org/grpc"

	inventorypb "github.com/insukuro/marketplace_v2/internal/pb/inventory"
)

const reserveTimeout = 5 * time.Second

type InventoryClient struct {
	client inventorypb.InventoryServiceClient
}

func NewInventoryClient(client inventorypb.InventoryServiceClient) *InventoryClient {
	return &InventoryClient{client: client}
}

func (c *InventoryClient) CheckAndReserve(ctx context.Context, orderID, itemID uint64, quantity int32) (int64, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, reserveTimeout)
	defer cancel()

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
