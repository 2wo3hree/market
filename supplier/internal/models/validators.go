package models

import (
	"errors"
	"strconv"
	"strings"
)

func (s SupplierStatus) Valid() bool {
    return s >= StatusActive && s <= StatusPending
}

// ValidateSupplierStatus проверяет валидность статуса
func (s SupplierStatus) Validate() error {
	if s < StatusActive || s > StatusDeleted {
		return errors.New("invalid supplier status")
	}
	return nil
}

func (s SupplierStatus) String() string {
	switch s {
	case StatusActive:
		return "active"
	case StatusBlocked:
		return "blocked"
	case StatusPending:
		return "pending"
	case StatusDeleted:
		return "deleted"
	default:
		return "unknown"
	}
}

// ValidateSuppliersFilter проверяет фильтр поиска поставщиков
func (f *SuppliersFilter) Validate() error {
	if f.Radius < 0 {
		return errors.New("radius must be positive")
	}
	
	// Валидация координат если указан радиус
	if f.Radius > 0 {
		if _, err := strconv.ParseFloat(f.NearLat, 64); err != nil {
			return errors.New("invalid latitude format")
		}
		if _, err := strconv.ParseFloat(f.NearLon, 64); err != nil {
			return errors.New("invalid longitude format")
		}
	}
	
	return nil
}

// ValidateCreateIn проверяет входные данные для создания поставщика
func (r *SupplierCreateIn) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("name is required")
	}
	if strings.TrimSpace(r.Address) == "" {
		return errors.New("address is required")
	}
	if strings.TrimSpace(r.Phone1) == "" {
		return errors.New("phone1 is required")
	}
	if _, err := strconv.ParseFloat(r.Lat, 64); err != nil {
		return errors.New("invalid latitude format")
	}
	if _, err := strconv.ParseFloat(r.Lon, 64); err != nil {
		return errors.New("invalid longitude format")
	}
	if r.CreatedBy <= 0 {
		return errors.New("created_by must be positive")
	}
	
	// Проверка статуса через преобразование
	status := SupplierStatusFromString(strconv.Itoa(r.Status))
	if err := status.Validate(); err != nil {
		return err
	}
	
	return nil
}

// ValidateUpdateIn проверяет входные данные для обновления поставщика
func (r *SupplierUpdateIn) Validate() error {
	if r.Id <= 0 {
		return errors.New("id must be positive")
	}
	if r.UpdatedBy <= 0 {
		return errors.New("updated_by must be positive")
	}
	
	// Валидация координат если они указаны
	if r.Lat != "" {
		if _, err := strconv.ParseFloat(r.Lat, 64); err != nil {
			return errors.New("invalid latitude format")
		}
	}
	if r.Lon != "" {
		if _, err := strconv.ParseFloat(r.Lon, 64); err != nil {
			return errors.New("invalid longitude format")
		}
	}
	
	// Проверка статуса если он указан
	if r.Status < 1 || r.Status > 4 {
        return errors.New("status must be between 1 and 4")
    }
	
	return nil
}

// Validate проверяет валидность модели поставщика
func (s *Supplier) Validate() error {
	if strings.TrimSpace(s.Name) == "" {
		return errors.New("name is required")
	}
	if strings.TrimSpace(s.Phone1) == "" {
		return errors.New("phone1 is required")
	}
	if err := s.Status.Validate(); err != nil {
		return err
	}
	
	// Валидация координат
	if _, err := strconv.ParseFloat(s.Lat, 64); err != nil {
		return errors.New("invalid latitude format")
	}
	if _, err := strconv.ParseFloat(s.Lon, 64); err != nil {
		return errors.New("invalid longitude format")
	}
	
	return nil
}

// Validate проверяет валидность продукта поставщика
func (p *SupplierProduct) Validate() error {
	if p.SupplierId <= 0 {
		return errors.New("supplier_id must be positive")
	}
	if p.ProductId <= 0 {
		return errors.New("product_id must be positive")
	}
	if p.Price <= 0 {
		return errors.New("price must be positive")
	}
	if p.DiscountRatio < 0 || p.DiscountRatio > 100 {
		return errors.New("discount_ratio must be between 0 and 100")
	}
	if p.MinOrderQuantity <= 0 {
		return errors.New("min_order_quantity must be positive")
	}
	return nil
}

// SupplierStatusFromString преобразует строку в SupplierStatus
func SupplierStatusFromString(s string) SupplierStatus {
    // parse as number first
    if num, err := strconv.Atoi(s); err == nil {
        return SupplierStatus(num)
    }
    
    // back to string parsing
    switch strings.ToLower(s) {
		case "active": 
			return StatusActive
		case "blocked": 
			return StatusBlocked
		case "pending": 
			return StatusPending
		case "deleted": 
			return StatusDeleted
		default: 
			return StatusActive
    }
}

// GetPhone2 возвращает телефон или пустую строку
func (s *Supplier) GetPhone2() string {
	if s.Phone2.Valid {
		return s.Phone2.String
	}
	return ""
}

// GetDescription возвращает описание или пустую строку
func (s *Supplier) GetDescription() string {
	if s.Description.Valid {
		return s.Description.String
	}
	return ""
}

// ValidateDeleteIn проверяет входные данные для удаления
func (d *SupplierDeleteIn) Validate() error {
	if d.Id <= 0 {
		return errors.New("id must be positive")
	}
	if d.DeletedBy <= 0 {
		return errors.New("deleted_by must be positive")
	}
	return nil
}

// ValidateProductAddIn проверяет входные данные для добавления продукта
func (p *SupplierProductAddIn) Validate() error {
	if p.SupplierID <= 0 {
		return errors.New("supplier_id must be positive")
	}
	if p.ProductID <= 0 {
		return errors.New("product_id must be positive")
	}
	if p.Price <= 0 {
		return errors.New("price must be positive")
	}
	if p.DiscountRatio < 0 || p.DiscountRatio > 100 {
		return errors.New("discount_ratio must be between 0 and 100")
	}
	if p.MinOrderQuantity <= 0 {
		return errors.New("min_order_quantity must be positive")
	}
	return nil
}
