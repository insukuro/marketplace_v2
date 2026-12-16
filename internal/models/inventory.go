package models

import "errors"

var ErrNotEnoughStock = errors.New("недостаточно товара на складе")

type Item struct {
	ID       uint64
	Name     string
	Quantity int32
	Price    int64
}
