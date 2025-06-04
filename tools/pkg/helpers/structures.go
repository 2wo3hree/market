package helpers

type Pagination struct {
	Limit  int64 `json:"limit"`
	Offset int64 `json:"offset"`
}

// GetLimit валидация значения limit
func (cf Pagination) GetLimit() uint64 {
	if cf.Limit == 0 || cf.Limit > 100 {
		return 100
	}
	return uint64(cf.Limit)
}

// GetOffset валидация значения offset
func (cf Pagination) GetOffset() uint64 {
	return uint64(cf.Offset)
}
