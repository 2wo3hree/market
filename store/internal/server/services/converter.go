package services

import (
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
		Status:  request.GetStatus(),
		OrderBy: request.GetOrderBy(),
	}

	if request.Phone1 != nil {
		filter.Phone1 = &request.Phone1.Value
	}
	if request.Phone2 != nil {
		filter.Phone2 = &request.Phone2.Value
	}
	if request.Lat != nil {
		filter.Lat = &request.Lat.Value
	}
	if request.Lng != nil {
		filter.Lng = &request.Lng.Value
	}

	return filter
}

// ====================================================================================================================

func convertToSearchResponse(result *[]*models.Store) *pb.StoreSearchResponse {
	data := make([]*pb.StoreResponse, len(*result))

	for i, val := range *result {
		data[i] = &pb.StoreResponse{
			Id:        val.Id,
			Name:      val.Name,
			Address:   val.Adress,
			Phone1:    val.Phone1,
			Phone2:    val.Phone2,
			Lat:       val.Lat,
			Lng:       val.Lng,
			Status:    val.Status,
			CreatedAt: val.CreatedAt.String(),
			CreatedBy: int64(val.CreatedBy),
		}
		if val.UpdatedAt.Valid != false {
			data[i].UpdatedAt = val.UpdatedAt.Time.String()
			data[i].UpdatedBy = val.UpdatedBy.Int64
		}

	}

	return &pb.StoreSearchResponse{
		Data: data,
	}

}
