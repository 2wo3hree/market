package httptools

type Details struct {
	Total int `json:"total"`
}

type Response struct {
	Message string `json:"message"`
}

// ================================================================================================================

// NewItemsResponse конструктор шаблонной структуры ответа списка
func NewItemsResponse[Input any, Result any](converter func(*Input) *Result, items []*Input, total int) ItemsResponse[Result] {
	result := ItemsResponse[Result]{
		Information: Details{
			Total: total,
		},
	}

	result.Items = make([]*Result, 0, len(items))
	for _, item := range items {
		result.Items = append(result.Items, converter(item))
	}

	return result
}

// ItemsResponse шаблонная структура ответа списка
type ItemsResponse[I any] struct {
	Items       []*I    `json:"data"`
	Information Details `json:"information"`
}

// ItemResponse ответ со структурой данных
type ItemResponse struct {
	Item        any     `json:"item"`
	Information Details `json:"information"`
}

// NewItemResponse конструктор ответа
func NewItemResponse(item any, total int) ItemResponse {
	return ItemResponse{
		Item: item,
		Information: Details{
			Total: total,
		},
	}
}

// ================================================================================================================

// SuccessResponse структура стандартного ответа
type SuccessResponse struct {
	Success bool `json:"success"`
}

// NewSuccessResponse конструктор ответа
func NewSuccessResponse(success bool) SuccessResponse {
	return SuccessResponse{
		Success: success,
	}
}
