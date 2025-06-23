package services

import (
    "time"
    
    pb "github.com/market/tools/pkg/supplier/grpc/gen"
    "github.com/market/tools/pkg/dbtools"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
    
    "supplier/internal/models"
)

// Unified time format
const timeFormat = time.RFC3339

// Update toSupplierFilter
func toSupplierFilter(req *pb.SupplierSearchRequest) (*models.SuppliersFilter, error) {
    if req == nil {
        return nil, status.Error(codes.InvalidArgument, "request cannot be nil")
    }

    filter := &models.SuppliersFilter{
        Name:    req.GetName(),
        Address: req.GetAddress(),
        Status:  models.SupplierStatus(req.GetStatus()),
        NearLat: req.GetNearLat(),
        NearLon: req.GetNearLon(),
        Radius:  int(req.GetRadius()),
    }
    
    filter.Limit = req.GetLimit()
    filter.Offset = req.GetOffset()
    
    return filter, nil
}

func toSupplierModel(req *pb.SupplierCreateRequest) (*models.Supplier, error) {
    if req == nil {
        return nil, status.Error(codes.InvalidArgument, "request cannot be nil")
    }

    statusVal := models.SupplierStatus(req.GetStatus())
    if !statusVal.Valid() {
        return nil, status.Error(codes.InvalidArgument, "invalid supplier status")
    }

    return &models.Supplier{
        Name:        req.GetName(),
        Address:     req.GetAddress(),
        Phone1:      req.GetPhone1(),
        Phone2:      dbtools.ToSqlNullString(req.GetPhone2()),
        Lat:         req.GetLat(),
        Lon:         req.GetLon(),
        Status:      statusVal,
        Description: dbtools.ToSqlNullString(req.GetDescription()),
        CreatedBy:   int(req.GetCreatedBy()),
    }, nil
}


func convertToSearchResponse(suppliers []*models.Supplier, total int64) *pb.SupplierSearchResponse {
    resp := &pb.SupplierSearchResponse{
        Data: make([]*pb.SupplierResponse, 0, len(suppliers)),
        Total: total,
    }

    for _, s := range suppliers {
        resp.Data = append(resp.Data, convertToSupplierResponse(s))
    }
    return resp
}

func convertToSupplierResponse(s *models.Supplier) *pb.SupplierResponse {
    if s == nil {
        return &pb.SupplierResponse{}
    }

    resp := &pb.SupplierResponse{
        Id:          s.Id,
        Name:        s.Name,
        Address:     s.Address,
        Phone1:      s.Phone1,
        Phone2:      s.GetPhone2(),
        Lat:         s.Lat,
        Lon:         s.Lon,
        Status:      int32(s.Status),
        Description: s.GetDescription(),
        CreatedAt:   s.CreatedAt.Format(timeFormat),
        CreatedBy:   int64(s.CreatedBy),
    }

    if s.UpdatedAt.Valid {
        resp.UpdatedAt = s.UpdatedAt.Time.Format(timeFormat)
        resp.UpdatedBy = s.UpdatedBy.Int64
    }

    if len(s.Products) > 0 {
        resp.Products = make([]*pb.SupplierProduct, len(s.Products))
        for i, p := range s.Products {
            resp.Products[i] = convertToProductResponse(p)
        }
    }

    return resp
}


func convertToProductsResponse(products []*models.SupplierProduct) *pb.SupplierProductsResponse {
    resp := &pb.SupplierProductsResponse{
        Products: make([]*pb.SupplierProduct, 0, len(products)),
    }

    for _, p := range products {
        sp := &pb.SupplierProduct{
            Id:               p.Id,
            SupplierId:       p.SupplierId,
            ProductId:        p.ProductId,
            Price:            p.Price,
            DiscountRatio:    int32(p.DiscountRatio),
            MinOrderQuantity: int32(p.MinOrderQuantity),
        }
        
        if !p.CreatedAt.IsZero() {
            sp.CreatedAt = p.CreatedAt.Format(time.RFC3339)
        }
        
        resp.Products = append(resp.Products, sp)
    }
    return resp
}

func convertToProductResponse(p *models.SupplierProduct) *pb.SupplierProduct {
    if p == nil {
        return &pb.SupplierProduct{}
    }
    
    sp := &pb.SupplierProduct{
        Id:               p.Id,
        SupplierId:       p.SupplierId,
        ProductId:        p.ProductId,
        Price:            p.Price,
        DiscountRatio:    int32(p.DiscountRatio),
        MinOrderQuantity: int32(p.MinOrderQuantity),
    }
    
    if !p.CreatedAt.IsZero() {
        sp.CreatedAt = p.CreatedAt.Format(time.RFC3339)
    }
    
    return sp
}


func toUpdateModel(req *pb.SupplierUpdateRequest) (*models.Supplier, error) {
    if req == nil {
        return nil, status.Error(codes.InvalidArgument, "request cannot be nil")
    }

    statusVal := models.SupplierStatus(req.GetStatus())
    if !statusVal.Valid() {
        return nil, status.Error(codes.InvalidArgument, "invalid supplier status")
    }

    return &models.Supplier{
        Id:          req.GetId(),
        Name:        req.GetName(),
        Address:     req.GetAddress(),
        Phone1:      req.GetPhone1(),
        Phone2:      dbtools.ToSqlNullString(req.GetPhone2()),
        Lat:         req.GetLat(),
        Lon:         req.GetLon(),
        Status:      statusVal,
        Description: dbtools.ToSqlNullString(req.GetDescription()),
        UpdatedBy:   dbtools.ToSqlNullInt64(req.GetUpdatedBy()),
    }, nil
}

func convertToDeleteResponse(deletedAt time.Time) *pb.SupplierDeleteResponse {
    return &pb.SupplierDeleteResponse{
        Time: deletedAt.Format(timeFormat),
    }
}

// func toSupplierProductModel(req *pb.SupplierProductAddRequest) *models.SupplierProduct {
//     return &models.SupplierProduct{
//         SupplierId:       req.GetSupplierId(),
//         ProductId:        req.GetProductId(),
//         Price:            req.GetPrice(),
//         DiscountRatio:    int(req.GetDiscountRatio()),
//         MinOrderQuantity: int(req.GetMinOrderQuantity()),
//     }
// }

// THE FOLLOWING CODE IS "TODO: FOR KAFKA INTEGRATION"
// func toOrderProcessedEvent(event *pb.OrderProcessedEvent) (*models.OrderProcessedEvent, error) {
//     if event == nil {
//         return nil, status.Error(codes.InvalidArgument, "event cannot be nil")
//     }

// 	items := make([]models.OrderItem, len(event.GetItems()))
// 	for i, item := range event.GetItems() {
// 		items[i] = models.OrderItem{
// 			ProductId: item.GetProductId(),
// 			Price:     item.GetPrice(),
// 			Quantity:  int(item.GetQuantity()),
// 		}
// 	}

// 	return &models.OrderProcessedEvent{
// 		SupplierId:   event.GetSupplierId(),
// 		OrderId:      event.GetOrderId(),
// 		NeedRestock:  event.GetNeedRestock(),
// 		Items:        items,
// 	}
// }
