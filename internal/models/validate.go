package models

import (
	"math"
)

type ValidationError string

func (e ValidationError) Error() string {
	return string(e)
}

// В PostgreSQL идентификаторы хранятся в знаковом BIGINT.
func ValidID(id uint64) bool {
	return id > 0 && id <= math.MaxInt64
}

func ValidateItemID(id uint64) error {
	if !ValidID(id) {
		return ValidationError("некорректный itemId")
	}
	return nil
}

func ValidateQuantity(itemID uint64, quantity int32) error {
	if err := ValidateItemID(itemID); err != nil {
		return err
	}
	if quantity <= 0 {
		return ValidationError("количество должно быть положительным")
	}
	return nil
}
