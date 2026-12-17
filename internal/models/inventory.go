package models

import "errors"

var (
	ErrNotEnoughStock      = errors.New("недостаточно товара на складе")
	ErrReservationConflict = errors.New("заказ уже зарезервирован с другими параметрами")
)

type Item struct {
	ID       uint64
	Name     string
	Quantity int32
	Price    int64
}
