package dbtools

import (
	"database/sql"
	"time"
)

// ToSqlNullInt64 утилита для преобразования формата данных
func ToSqlNullInt64(value int64) sql.NullInt64 {
	return sql.NullInt64{Valid: true, Int64: value}
}

// ToSqlNullString утилита для преобразования формата данных
func ToSqlNullString(value string) sql.NullString {
	if len(value) == 0 {
		return sql.NullString{}
	}
	return sql.NullString{Valid: true, String: value}
}

// ToSqlNullTime утилита для преобразования формата данных
func ToSqlNullTime(value *time.Time) sql.NullTime {
	if value == nil {
		return sql.NullTime{Valid: false}
	}
	return sql.NullTime{Valid: true, Time: *value}
}
