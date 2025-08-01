package services

import (
	"time"

	"payment/internal/model"

	"github.com/market/tools/pkg/helpers"
	pb "github.com/market/tools/pkg/payment/grpc/gen"
)

func toPaymentMethodFilter(request *pb.PaymentMethodSearchRequest) *model.PaymentMethodsFilter {
	return &model.PaymentMethodsFilter{
		Pagination: helpers.Pagination{
			Limit:  request.GetLimit(),
			Offset: request.GetOffset(),
		},
		Name:        request.GetName(),
		Type:        request.GetType(),
		Description: request.GetDescription(),
		IsActive:    request.GetIsActive(),
		OrderBy:     request.GetOrderBy(),
	}
}

func toPaymentMethodCreateIn(request *pb.PaymentMethodCreateRequest) *model.PaymentMethod {
	return &model.PaymentMethod{
		Name:        request.GetName(),
		Type:        request.GetType(),
		Description: request.GetDescription(),
		IsActive:    true,
		CreatedBy:   request.GetCreatedBy(),
	}
}

func toPaymentMethodUpdateIn(request *pb.PaymentMethodUpdateRequest) *model.PaymentMethod {
	updatedBy := request.GetUpdatedBy()
	return &model.PaymentMethod{
		ID:          request.GetId(),
		Name:        request.GetName(),
		Type:        request.GetType(),
		Description: request.GetDescription(),
		IsActive:    request.GetIsActive(),
		UpdatedBy:   &updatedBy,
	}
}

// ====================================================================================================================

func convertToSearchResponse(result *[]*model.PaymentMethod) *pb.PaymentMethodSearchResponse {
	if result == nil {
		return &pb.PaymentMethodSearchResponse{Data: []*pb.PaymentMethodResponse{}}
	}
	data := make([]*pb.PaymentMethodResponse, len(*result))
	for i, val := range *result {
		data[i] = &pb.PaymentMethodResponse{
			Id:          val.ID,
			Name:        val.Name,
			Type:        val.Type,
			Description: val.Description,
			IsActive:    val.IsActive,
			CreatedAt:   val.CreatedAt.String(),
			CreatedBy:   val.CreatedBy,
		}
		if val.UpdatedAt != nil {
			data[i].UpdatedAt = val.UpdatedAt.String()
			data[i].UpdatedBy = *val.UpdatedBy
		}
	}
	return &pb.PaymentMethodSearchResponse{
		Data: data,
	}
}

func convertToPaymentMethodResponse(result *model.PaymentMethod) *pb.PaymentMethodResponse {
	if result == nil {
		return &pb.PaymentMethodResponse{}
	}
	res := &pb.PaymentMethodResponse{
		Id:          result.ID,
		Name:        result.Name,
		Type:        result.Type,
		Description: result.Description,
		IsActive:    result.IsActive,
		CreatedAt:   result.CreatedAt.String(),
		CreatedBy:   result.CreatedBy,
	}
	if result.UpdatedAt != nil {
		res.UpdatedAt = result.UpdatedAt.String()
		res.UpdatedBy = *result.UpdatedBy
	}
	return res
}

func convertToDeleteResponse(result *time.Time) *pb.PaymentMethodDeleteResponse {
	return &pb.PaymentMethodDeleteResponse{
		Time: result.String(),
	}
}
