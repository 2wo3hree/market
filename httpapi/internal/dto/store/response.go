package store

import "time"

// StoresResponse структура ответа со списком
type StoresResponse struct {
	Data []*Store `json:"data"`
}

// StoreResponce структура ответа
type StoreResponce struct {
	Id        int64      `json:"id"`
	Name      string     `json:"name"`
	Address   string     `json:"address"`
	Phone1    *int64     `json:"phone1,omitempty"`
	Phone2    *int64     `json:"phone2,omitempty"`
	Lat       *string    `json:"lat,omitempty"`
	Lng       *string    `json:"lng,omitempty"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	CreatedBy int64      `json:"created_by"`
	UpdatedAt *time.Time `json:"updated_at"`
	UpdatedBy int64      `json:"updated_by"`
}
