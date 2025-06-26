package payment

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"httpapi/internal/models"

	paymentpb "github.com/market/tools/pkg/payment/grpc/gen"
)

// PaymentMethodService реализация сервиса для работы с методами платежей
type PaymentMethodService struct {
	logger  *zap.Logger
	timeout time.Duration
	client  paymentpb.PaymentMethodGrpcClient
}

// NewPaymentMethodService конструктор для PaymentMethodService
func NewPaymentMethodService(logger *zap.Logger, timeout time.Duration, addr string) (PaymentMethodServiceInterface, error) {
	ts := timeout
	if ts.Seconds() == 0 {
		ts = DefaultClientServiceTimeout
	}

	conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to payment service: %w", err)
	}

	return &PaymentMethodService{
		logger:  logger,
		timeout: ts,
		client:  paymentpb.NewPaymentMethodGrpcClient(conn),
	}, nil
}

// Search возвращает список методов платежей по фильтру
func (s *PaymentMethodService) Search(ctx context.Context, in *models.PaymentMethodSearchIn) (*models.PaymentMethodSearchOut, error) {
	s.logger.Info("PaymentMethodService.Search called", zap.Any("request", in))

	req := &paymentpb.PaymentMethodSearchRequest{
		Name:        in.Name,
		Type:        in.Type,
		Description: in.Description,
		IsActive:    in.IsActive == "true",
		OrderBy:     in.OrderBy,
		Limit:       in.Limit,
		Offset:      in.Offset,
	}

	resp, err := s.client.SearchGrpc(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to search payment methods: %w", err)
	}

	data := make([]*models.PaymentMethodOut, len(resp.Data))
	for i, item := range resp.Data {
		createdAt, _ := time.Parse(time.RFC3339, item.CreatedAt)
		var updatedAt *time.Time
		if item.UpdatedAt != "" {
			t, _ := time.Parse(time.RFC3339, item.UpdatedAt)
			updatedAt = &t
		}

		data[i] = &models.PaymentMethodOut{
			Id:          item.Id,
			Name:        item.Name,
			Type:        item.Type,
			Description: item.Description,
			IsActive:    item.IsActive,
			CreatedAt:   createdAt,
			CreatedBy:   int(item.CreatedBy),
			UpdatedAt:   updatedAt,
			UpdatedBy:   int(item.UpdatedBy),
		}
	}

	return &models.PaymentMethodSearchOut{Data: data}, nil
}

// Item получение метода платежа по идентификатору
func (s *PaymentMethodService) Item(ctx context.Context, id int64) (*models.PaymentMethodOut, error) {
	s.logger.Info("PaymentMethodService.Item called", zap.Int64("id", id))

	if id <= 0 {
		return nil, fmt.Errorf("invalid payment method id: %d", id)
	}

	resp, err := s.client.ItemGrpc(ctx, &paymentpb.PaymentMethodItemRequest{Id: id})
	if err != nil {
		return nil, fmt.Errorf("failed to get payment method: %w", err)
	}

	createdAt, _ := time.Parse(time.RFC3339, resp.CreatedAt)
	var updatedAt *time.Time
	if resp.UpdatedAt != "" {
		t, _ := time.Parse(time.RFC3339, resp.UpdatedAt)
		updatedAt = &t
	}

	return &models.PaymentMethodOut{
		Id:          resp.Id,
		Name:        resp.Name,
		Type:        resp.Type,
		Description: resp.Description,
		IsActive:    resp.IsActive,
		CreatedAt:   createdAt,
		CreatedBy:   int(resp.CreatedBy),
		UpdatedAt:   updatedAt,
		UpdatedBy:   int(resp.UpdatedBy),
	}, nil
}

// Create создание нового метода платежа
func (s *PaymentMethodService) Create(ctx context.Context, in *models.PaymentMethodCreateIn) (*models.PaymentMethodOut, error) {
	s.logger.Info("PaymentMethodService.Create called", zap.Any("request", in))

	req := &paymentpb.PaymentMethodCreateRequest{
		Name:        in.Name,
		Type:        in.Type,
		Description: in.Description,
		CreatedBy:   int64(in.CreatedBy),
	}

	resp, err := s.client.CreateGrpc(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to create payment method: %w", err)
	}

	createdAt, _ := time.Parse(time.RFC3339, resp.CreatedAt)
	var updatedAt *time.Time
	if resp.UpdatedAt != "" {
		t, _ := time.Parse(time.RFC3339, resp.UpdatedAt)
		updatedAt = &t
	}

	return &models.PaymentMethodOut{
		Id:          resp.Id,
		Name:        resp.Name,
		Type:        resp.Type,
		Description: resp.Description,
		IsActive:    resp.IsActive,
		CreatedAt:   createdAt,
		CreatedBy:   int(resp.CreatedBy),
		UpdatedAt:   updatedAt,
		UpdatedBy:   int(resp.UpdatedBy),
	}, nil
}

// Update обновление метода платежа
func (s *PaymentMethodService) Update(ctx context.Context, in *models.PaymentMethodUpdateIn) (*models.PaymentMethodOut, error) {
	s.logger.Info("PaymentMethodService.Update called", zap.Any("request", in))

	req := &paymentpb.PaymentMethodUpdateRequest{
		Id:          in.Id,
		Name:        in.Name,
		Type:        in.Type,
		Description: in.Description,
		IsActive:    in.IsActive,
		UpdatedBy:   int64(in.UpdatedBy),
	}

	resp, err := s.client.UpdateGrpc(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to update payment method: %w", err)
	}

	createdAt, _ := time.Parse(time.RFC3339, resp.CreatedAt)
	var updatedAt *time.Time
	if resp.UpdatedAt != "" {
		t, _ := time.Parse(time.RFC3339, resp.UpdatedAt)
		updatedAt = &t
	}

	return &models.PaymentMethodOut{
		Id:          resp.Id,
		Name:        resp.Name,
		Type:        resp.Type,
		Description: resp.Description,
		IsActive:    resp.IsActive,
		CreatedAt:   createdAt,
		CreatedBy:   int(resp.CreatedBy),
		UpdatedAt:   updatedAt,
		UpdatedBy:   int(resp.UpdatedBy),
	}, nil
}

// Delete мягкое удаление метода платежа
func (s *PaymentMethodService) Delete(ctx context.Context, in *models.PaymentMethodDeleteIn) (*models.PaymentMethodDeleteOut, error) {
	s.logger.Info("PaymentMethodService.Delete called", zap.Any("request", in))

	req := &paymentpb.PaymentMethodDeleteRequest{
		Id:        in.Id,
		DeletedBy: in.DeletedBy,
	}

	resp, err := s.client.DeleteGrpc(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to delete payment method: %w", err)
	}

	deletedAt, _ := time.Parse(time.RFC3339, resp.Time)
	return &models.PaymentMethodDeleteOut{
		Time: &deletedAt,
	}, nil
}
