package services

import (
	"time"

	pb "github.com/market/tools/pkg/catalog/grpc/gen"
	"github.com/market/tools/pkg/dbtools"
	"github.com/market/tools/pkg/helpers"

	"supplier/internal/models"
)

func toCategoryFilter(request *pb.CategorySearchRequest) *models.SuppliersFilter {
	isArchive := false
	if request.GetIsArchive() == "true" {
		isArchive = true
	}
	return &models.SuppliersFilter{
		Pagination: helpers.Pagination{
			Limit:  request.GetLimit(),
			Offset: request.GetOffset(),
		},
		Name:        request.GetName(),
		Address:     request.GetParentId(),
		Status:   	 models.StatusOneActive,
		Description: request.GetDescription(),
		OrderBy:     request.GetOrderBy(),
	}
}

func toCategoryCreateIn(request *pb.CategoryCreateRequest) *models.Suppliers {
	return &models.Suppliers{
		Name:        request.GetName(),
		Address:     request.GetParentId(),
		Status:   	 models.StatusOneActive,
		Description: request.GetDescription(),
		CreatedBy:   int(request.GetCreatedBy()),
	}
}

func toCategoryUpdateIn(request *pb.CategoryUpdateRequest) *models.Suppliers {
	return &models.Suppliers{
		Id:          request.GetId(),
		Name:        request.GetName(),
		Address:     request.GetParentId(),
		Status:   	 models.StatusOneActive,
		Description: request.GetDescription(),
		UpdatedBy:   dbtools.ToSqlNullInt64(request.GetUpdatedBy()),
	}
}

// ====================================================================================================================

func convertToSearchResponse(result *[]*models.Suppliers) *pb.SupplierSearchResponse {
	data := make([]*pb.CategoryResponse, len(*result))
	for i, val := range *result {

		data[i] = &pb.CategoryResponse{
			Id:          val.Id,
			Name:        val.Name,
			ParentId:    val.ParentId,
			Description: val.Description,
			IsArchive:   val.IsArchive,
			CreatedAt:   val.CreatedAt.String(),
			CreatedBy:   int64(val.CreatedBy),
		}
		if val.UpdatedAt.Valid != false {
			data[i].UpdatedAt = val.UpdatedAt.Time.String()
			data[i].UpdatedBy = val.UpdatedBy.Int64
		}
	}
	return &pb.CategorySearchResponse{
		Data: data,
	}
}

func convertToCategoryResponse(result *models.Category) *pb.CategoryResponse {
	if result == nil {
		return &pb.CategoryResponse{}
	}
	res := &pb.CategoryResponse{
		Id:          result.Id,
		Name:        result.Name,
		ParentId:    result.ParentId,
		Description: result.Description,
		IsArchive:   result.IsArchive,
		CreatedAt:   result.CreatedAt.String(),
		CreatedBy:   int64(result.CreatedBy),
	}
	if result.UpdatedAt.Valid != false {
		res.UpdatedAt = result.UpdatedAt.Time.String()
		res.UpdatedBy = result.UpdatedBy.Int64
	}
	return res
}

func convertToCategoryDeleteResponse(result *time.Time) *pb.CategoryDeleteResponse {
	return &pb.CategoryDeleteResponse{
		Time: result.String(),
	}
}
