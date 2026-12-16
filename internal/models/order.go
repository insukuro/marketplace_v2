package models

type Order struct {
	ID        uint64
	UserID    uint64
	ItemID    uint64
	Quantity  int32
	Total     int64
	Status    string
	CreatedAt string
}
