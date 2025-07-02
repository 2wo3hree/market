package repository

import (
	"database/sql"
	"time"

	"orders/internal/models"
)

func sqlUnwrapINT64(s sql.NullInt64) int64 {
	if s.Valid {
		return s.Int64
	}
	return 0
}
func sqlUnWrapTime(s sql.NullTime) *time.Time {
	if s.Valid {
		return &s.Time
	}
	return nil
}
func sqlUnwrapString(s sql.NullString) string {
	if s.Valid {
		return s.String
	}
	return ""
}
func sqlUnwrapInt32(s sql.NullInt32) int32 {
	if s.Valid {
		return s.Int32
	}
	return 0
}

func totalChecker(item *models.OrderItem, oldItem *models.OrderItem) int64 {
	if item == nil || oldItem == nil {
		return 0
	}
	var total int64

	if item.Unit_price != 0 {
		total = item.Unit_price
	} else {
		total = oldItem.Unit_price
	}

	if item.Quantity != 0 {
		total = total * int64(item.Quantity)
	} else {
		total = total * int64(oldItem.Quantity)
	}

	if item.Discount_ratio != 0 {
		total = total - total*item.Discount_ratio/100

	} else {
		if oldItem.Discount_ratio == 0 {

		} else {
			total = total - total*oldItem.Discount_ratio/100
		}
	}
	return total

}
