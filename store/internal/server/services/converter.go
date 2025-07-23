package services

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2/log"
	"github.com/market/tools/pkg/dbtools"
	"github.com/market/tools/pkg/helpers"
	pb "github.com/market/tools/pkg/store/grpc/gen/store"
	"google.golang.org/protobuf/types/known/wrapperspb"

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
		Status:  mapEnumToStatus(request.GetStatus()),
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

func toStoreCreateIn(request *pb.StoreCreateRequest) *models.Store {
	filter := &models.Store{
		Name:      request.GetName(),
		Address:   request.GetAddress(),
		Status:    mapEnumToStatus(request.Status),
		CreatedBy: request.GetCreatedBy(),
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

func toCategoryUpdateIn(request *pb.StoreUpdateRequest) *models.StoresUpdateFilter {
	filter := &models.StoresUpdateFilter{
		Id:        request.Id,
		UpdatedBy: dbtools.ToSqlNullInt64(request.GetUpdatedBy()),
	}
	if request.Name != nil {
		filter.Name = &request.GetName().Value
	}
	if request.Address != nil {
		filter.Address = &request.GetAddress().Value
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
	if request.Status != nil {
		filter.Status = mapOptionalStatusToEnum(request.GetStatus())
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
			Status:    mapStatusToEnum(val.Status),
			CreatedAt: val.CreatedAt.String(),
			CreatedBy: val.CreatedBy,
		}
		if val.Phone1 != nil {
			data[i].Phone1 = wrapperspb.Int64(*val.Phone1)
		}
		if val.Phone2 != nil {
			data[i].Phone2 = wrapperspb.Int64(*val.Phone2)
		}
		if val.Lat != nil {
			data[i].Lat = wrapperspb.String(*val.Lat)
		}
		if val.Lng != nil {
			data[i].Lng = wrapperspb.String(*val.Lng)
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

func convertToCategoryResponse(result *models.Store) *pb.StoreResponse {
	if result == nil {
		return &pb.StoreResponse{}
	}

	res := &pb.StoreResponse{
		Id:        result.Id,
		Name:      result.Name,
		Address:   result.Address,
		Status:    mapStatusToEnum(result.Status),
		CreatedAt: result.CreatedAt.String(),
		CreatedBy: result.CreatedBy,
		UpdatedAt: result.UpdatedAt.Time.String(),
		UpdatedBy: result.UpdatedBy.Int64,
	}
	if result.Phone1 != nil {
		res.Phone1 = wrapperspb.Int64(*result.Phone1)
	}
	if result.Phone2 != nil {
		res.Phone2 = wrapperspb.Int64(*result.Phone2)
	}
	if result.Lat != nil {
		res.Lat = wrapperspb.String(*result.Lat)
	}
	if result.Lng != nil {
		res.Lng = wrapperspb.String(*result.Lng)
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

func mapStatusToEnum(s string) pb.StoreStatus {
	switch s {
	case "работает":
		return pb.StoreStatus_WORKING
	case "закрыт":
		return pb.StoreStatus_CLOSED
	case "не_принимает":
		return pb.StoreStatus_NOT_ACCEPTING
	case "карантин":
		return pb.StoreStatus_QUARANTINE
	default:
		return pb.StoreStatus_UNKNOWN
	}
}

func mapEnumToStatus(s pb.StoreStatus) string {
	fmt.Println("status", s)

	switch s {
	case pb.StoreStatus_WORKING:
		return "работает"
	case pb.StoreStatus_CLOSED:
		return "закрыт"
	case pb.StoreStatus_NOT_ACCEPTING:
		return "не_принимает"
	case pb.StoreStatus_QUARANTINE:
		return "карантин"
	default:
		return "работает"
	}
}

func mapOptionalStatusToEnum(s *wrapperspb.Int32Value) *string {
	if s == nil {
		return nil
	}

	var result string
	switch pb.StoreStatus(s.Value) {
	case pb.StoreStatus_WORKING:
		result = "работает"
	case pb.StoreStatus_CLOSED:
		result = "закрыт"
	case pb.StoreStatus_NOT_ACCEPTING:
		result = "не_принимает"
	case pb.StoreStatus_QUARANTINE:
		result = "карантин"
	default:
		return nil
	}

	return &result
}
