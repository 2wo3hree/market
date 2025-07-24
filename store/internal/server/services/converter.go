package services

import (
	"time"

	"github.com/gofiber/fiber/v2/log"
	"github.com/market/tools/pkg/dbtools"
	"github.com/market/tools/pkg/helpers"
	pb "github.com/market/tools/pkg/store/grpc/gen/store"

	"store/internal/models"
)

func toStoreSearchRequest(request *pb.StoreSearchRequest) *models.StoresFilter {
	filter := &models.StoresFilter{
		Pagination: helpers.Pagination{
			Limit:  request.GetLimit(),
			Offset: request.GetOffset(),
		},
		Name:    request.GetName(),
		Address: request.GetAddress(),
		Phone1:  request.GetPhone1(),
		Phone2:  request.GetPhone2(),
		Lat:     request.GetLat(),
		Lng:     request.GetLng(),
		Status:  request.GetStatus(),
		OrderBy: request.GetOrderBy(),
	}

	return filter
}

func toStoreCreateIn(request *pb.StoreCreateRequest) *models.Store {
	filter := &models.Store{
		Name:      request.GetName(),
		Address:   request.GetAddress(),
		Phone1:    request.GetPhone1(),
		Phone2:    request.GetPhone2(),
		Lat:       request.GetLat(),
		Lng:       request.GetLng(),
		Status:    request.GetStatus(),
		CreatedBy: request.GetCreatedBy(),
	}

	return filter
}

func toCategoryUpdateIn(request *pb.StoreUpdateRequest) *models.Store {
	filter := &models.Store{
		Id:        request.Id,
		Name:      request.GetName(),
		Address:   request.GetAddress(),
		Phone1:    request.GetPhone1(),
		Phone2:    request.GetPhone2(),
		Lat:       request.GetLat(),
		Lng:       request.GetLng(),
		Status:    request.GetStatus(),
		UpdatedBy: dbtools.ToSqlNullInt64(request.GetUpdatedBy()),
	}

	return filter
}

// ====================================================================================================================

func convertToSearchResponse(result *[]*models.Store) *pb.StoreSearchResponse {
	if result == nil {
		log.Warn("convertToSearchResponse: got nil input")
		return &pb.StoreSearchResponse{Data: []*pb.StoreResponse{}}
	}

	data := make([]*pb.StoreResponse, len(*result))

	for i, val := range *result {
		data[i] = &pb.StoreResponse{
			Id:        val.Id,
			Name:      val.Name,
			Address:   val.Address,
			Phone1:    val.Phone1,
			Phone2:    val.Phone2,
			Lat:       val.Lat,
			Lng:       val.Lng,
			Status:    val.Status,
			CreatedAt: val.CreatedAt.String(),
			CreatedBy: val.CreatedBy,
		}

		if val.UpdatedAt.Valid {
			data[i].UpdatedAt = val.UpdatedAt.Time.String()
			data[i].UpdatedBy = val.UpdatedBy.Int64
		}

	}

	return &pb.StoreSearchResponse{
		Data: data,
	}

}

func convertToStoreResponse(result *models.Store) *pb.StoreResponse {
	if result == nil {
		return &pb.StoreResponse{}
	}

	res := &pb.StoreResponse{
		Id:        result.Id,
		Name:      result.Name,
		Address:   result.Address,
		Phone1:    result.Phone1,
		Phone2:    result.Phone2,
		Lat:       result.Lat,
		Lng:       result.Lng,
		Status:    result.Status,
		CreatedAt: result.CreatedAt.String(),
		CreatedBy: result.CreatedBy,
	}
	if result.UpdatedAt.Valid {
		res.UpdatedAt = result.UpdatedAt.Time.String()
		res.UpdatedBy = result.UpdatedBy.Int64
	}

	return res
}

func convertToStoreDeleteResponse(result *time.Time) *pb.StoreDeleteResponse {
	return &pb.StoreDeleteResponse{
		Time: result.String(),
	}
}
