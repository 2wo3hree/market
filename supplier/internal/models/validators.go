package models

import "errors"

func (s SupplierStatus) Valid() bool {
    return s >= StatusActive && s <= StatusPending
}

func (s SupplierStatus) String() string {
    
	switch s {
		case StatusActive: 
			return "active"

		case StatusBlocked: 
			return "blocked"

		case StatusPending: 
			return "pending"

		default: 
			return "unknown"
    }

}

func (f *SuppliersFilter) Validate() error {
    
	if f.Radius < 0 {
        return errors.New("radius must be positive")
    }

    return nil
}

func (r *SupplierUpdateIn) Validate() error {
    
	if r.Id == 0 {
        return errors.New("id is required")
    }

    if r.UpdatedBy == 0 {
        return errors.New("updated_by is required")
    }

    return nil
}

func (s *Supplier) Validate() error {
    
	if s.Name == "" {
        return errors.New("name is required")
    }
    
	if s.Phone1 == "" {
        return errors.New("phone1 is required")
    }
    
	if !s.Status.Valid() {
        return errors.New("invalid status")
    }

    return nil
}

func (p *SupplierProduct) Validate() error {
    
	if p.SupplierId == 0 {
        return errors.New("supplier_id is required")
    }
    
	if p.ProductId == 0 {
        return errors.New("product_id is required")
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

func SupplierStatusFromString(s string) SupplierStatus {
    
	switch s {
		case "active": 
			return StatusActive

		case "blocked": 
			return StatusBlocked

		case "pending": 
			return StatusPending

		default: 
			return StatusActive
    }

}

func (s *Supplier) GetPhone2() string {
   
    if s.Phone2.Valid {
        return s.Phone2.String
    }

    return ""
}

func (s *Supplier) GetDescription() string {
    
    if s.Description.Valid {
        return s.Description.String
    }
    
    return ""
}
