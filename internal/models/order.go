package models

import (
	"math"
	"time"
)

const (
	OrderPending   = "pending"
	OrderConfirmed = "confirmed"
)

type Order struct {
	ID        uint64
	UserID    uint64
	ItemID    uint64
	Quantity  int32
	Total     int64
	Status    string
	CreatedAt time.Time
}

func OrderTotal(price int64, quantity int32) (int64, error) {
	if quantity <= 0 || price < 0 || price > math.MaxInt64/int64(quantity) {
		return 0, ValidationError("некорректная сумма заказа")
	}
	return price * int64(quantity), nil
}
