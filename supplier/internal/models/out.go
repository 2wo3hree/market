package models

import "time"

type SupplierOut struct {
	Id          int64                `json:"id"`
	Name        string               `json:"name"`
	Address     string               `json:"address"`
	Phone1      string               `json:"phone1"`
	Phone2      *string              `json:"phone2,omitempty"`
	Lat         string               `json:"lat"`
	Lon         string               `json:"lon"`
	Status      string               `json:"status"`
	Description *string              `json:"description,omitempty"`
	CreatedAt   time.Time            `json:"created_at"`
	CreatedBy   int64                `json:"created_by"`
	UpdatedAt   *time.Time           `json:"updated_at,omitempty"`
	Products    []SupplierProductOut `json:"products,omitempty"`
}

type SupplierProductOut struct {
    ProductId        int64  `json:"product_id"`
    Price            int64  `json:"price"`
    DiscountRatio    int    `json:"discount_ratio"`
    MinOrderQuantity int    `json:"min_order_quantity"`
}

type SupplierListOut struct {
    Data  []*SupplierOut `json:"data"`
    Total int64          `json:"total"`
}

type PingOut struct {
	Data bool `json:"data"`
}

func ConvertSupplierToOut(s *Supplier) *SupplierOut {
    if s == nil {
        return nil
    }
    
    out := &SupplierOut{
        Id:        s.Id,
        Name:      s.Name,
        Address:   s.Address,
        Phone1:    s.Phone1,
        Lat:       s.Lat,
        Lon:       s.Lon,
        Status:    s.Status.String(),
        CreatedAt: s.CreatedAt,
        CreatedBy: int64(s.CreatedBy),
    }
    
    if s.Phone2.Valid {
        out.Phone2 = &s.Phone2.String
    }
    
    if s.Description.Valid {
        out.Description = &s.Description.String
    }
    
    if s.UpdatedAt.Valid {
        out.UpdatedAt = &s.UpdatedAt.Time
    }
    
    if s.Products != nil {
        out.Products = make([]SupplierProductOut, len(s.Products))
        for i, p := range s.Products {
            out.Products[i] = ConvertSupplierProductToOut(p)
        }
    }
    
    return out
}

func ConvertSuppliersToSearchOut(suppliers []*Supplier, total int64) *SupplierListOut {
    out := &SupplierListOut{
        Data:  make([]*SupplierOut, len(suppliers)),
        Total: total,
    }
    
    for i, s := range suppliers {
        out.Data[i] = ConvertSupplierToOut(s)
    }
    
    return out
}

func ConvertSupplierProductToOut(p *SupplierProduct) SupplierProductOut {
    return SupplierProductOut{
        ProductId:        p.ProductId,
        Price:            p.Price,
        DiscountRatio:    p.DiscountRatio,
        MinOrderQuantity: p.MinOrderQuantity,
    }
}

type SupplierDeleteOut struct {
    DeletedAt *time.Time `json:"deleted_at"`
    Success   bool       `json:"success"`
}
