package models

import "time"

// CategorySearchOut ответ со списком категорий / подкатегорий товаров
type CategorySearchOut struct {
	Data []*CategoryOut `json:"data"`
}

func ConvertCategoryToSearchOut(items *[]*Category) *CategorySearchOut {
	if len(*items) == 0 {
		return &CategorySearchOut{}
	}
	result := make([]*CategoryOut, 0, len(*items))
	for _, item := range *items {
		result = append(result, ConvertCategoryToOut(item))
	}
	return &CategorySearchOut{
		Data: result,
	}
}

// CategoryOut ответ с категорией товара
type CategoryOut struct {
	Id          int64      `json:"id"`
	Name        string     `json:"name"`
	ParentId    int64      `json:"parent_id"`
	Description string     `json:"description"`
	IsArchive   bool       `json:"is_archive"`
	CreatedAt   time.Time  `json:"created_at"`
	CreatedBy   int        `json:"created_by"`
	UpdatedAt   *time.Time `json:"updated_at"`
	UpdatedBy   int        `json:"updated_by"`
}

func ConvertCategoryToOut(item *Category) *CategoryOut {
	if item == nil {
		return &CategoryOut{}
	}
	out := &CategoryOut{
		Id:          item.Id,
		Name:        item.Name,
		ParentId:    item.ParentId,
		Description: item.Description,
		IsArchive:   item.IsArchive,
		CreatedAt:   item.CreatedAt,
		CreatedBy:   item.CreatedBy,
	}
	if item.UpdatedAt.Valid {
		out.UpdatedAt = &item.UpdatedAt.Time
		out.UpdatedBy = int(item.UpdatedBy.Int64)
	}

	return out
}

// CategoryDeleteOut ответ на удаление категории / подкатегории
type CategoryDeleteOut struct {
	Time *time.Time `json:"time"`
}

type PingOut struct {
	Data bool `json:"data"`
}

// AttributeSearchOut ответ со списком атрибутов
type AttributeSearchOut struct {
	Data []*AttributeOut `json:"data"`
}

// AttributeOut ответ с атрибутом
type AttributeOut struct {
	Id    int64  `json:"id"`
	Name  string `json:"name"`
	Value string `json:"value"`
}

func ConvertAttributeToOut(item *Attribute) *AttributeOut {
	if item == nil {
		return &AttributeOut{}
	}
	return &AttributeOut{
		Id:    item.Id,
		Name:  item.Name,
		Value: item.Value,
	}
}

func ConvertAttributeToSearchOut(items *[]*Attribute) *AttributeSearchOut {
	if len(*items) == 0 {
		return &AttributeSearchOut{}
	}
	result := make([]*AttributeOut, 0, len(*items))
	for _, item := range *items {
		result = append(result, ConvertAttributeToOut(item))
	}
	return &AttributeSearchOut{
		Data: result,
	}
}
