package models

// Attributes список атрибутов
type Attributes []*Attribute

// Attribute бизнес-сущность атрибута товара
type Attribute struct {
	Id    int64  `json:"id"`
	Name  string `json:"name"`
	Value string `json:"value"`
}
