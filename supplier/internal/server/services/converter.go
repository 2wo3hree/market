package services

import (
	"time"

	pb "github.com/market/tools/pkg/supplier/grpc/gen"
	"github.com/market/tools/pkg/dbtools"
	"github.com/market/tools/pkg/helpers"

	"supplier/internal/models"
)

func toSuppliersFilter(request *pb.SuppliersSearchRequest) *models.SuppliersFilter {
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

func toSuppliersCreateIn(request *pb.SuppliersCreateRequest) *models.Suppliers {
	return &models.Suppliers{
		Name:        request.GetName(),
		Address:     request.GetParentId(),
		Status:   	 models.StatusOneActive,
		Description: request.GetDescription(),
		CreatedBy:   int(request.GetCreatedBy()),
	}
}

func toSuppliersUpdateIn(request *pb.SuppliersUpdateRequest) *models.Suppliers {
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
	data := make([]*pb.SuppliersResponse, len(*result))
	for i, val := range *result {

		data[i] = &pb.SuppliersResponse{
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
	return &pb.SuppliersSearchResponse{
		Data: data,
	}
}

func convertToSuppliersResponse(result *models.Suppliers) *pb.SuppliersResponse {
	if result == nil {
		return &pb.SuppliersResponse{}
	}
	res := &pb.SuppliersResponse{
		Id:          result.Id,
		Name:        result.Name,

		Address:    result.Address,
		IsArchive:   result.IsArchive,

		Description: result.Description,
		CreatedAt:   result.CreatedAt.String(),
		CreatedBy:   int64(result.CreatedBy),
	}
	if result.UpdatedAt.Valid != false {
		res.UpdatedAt = result.UpdatedAt.Time.String()
		res.UpdatedBy = result.UpdatedBy.Int64
	}
	return res
}

func convertToSuppliersDeleteResponse(result *time.Time) *pb.SuppliersDeleteResponse {
	return &pb.SuppliersDeleteResponse{
		Time: result.String(),
	}
}
