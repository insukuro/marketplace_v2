package models

type OrderCreated struct {
	OrderID  uint64 `json:"order_id"`
	ItemID   uint64 `json:"item_id"`
	Quantity int32  `json:"quantity"`
	Total    int64  `json:"total"`
}

type Sales struct {
	Orders   int64
	Quantity int64
	Revenue  int64
}
