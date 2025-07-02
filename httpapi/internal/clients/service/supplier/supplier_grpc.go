package supplier

import (
	"context"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/market/tools/pkg/supplier/grpc/gen"
	"github.com/market/tools/pkg/httptools"

	models "httpapi/internal/models/supplier"
)

// supplierClientGrpc структура GRPC-клиента (третья конкретная фабрика)
type supplierClientGrpc struct {
	client pb.SupplierGrpcServiceClient
	logger *zap.Logger
}

func NewSupplierClientGrpc(clientConn grpc.ClientConnInterface, logger *zap.Logger) SupplierServices {
	return &supplierClientGrpc{
		client: pb.NewSupplierGrpcServiceClient(clientConn),
		logger: logger,
	}
}

func (c *supplierClientGrpc) Search(ctx context.Context, in *models.SupplierSearchIn) (*models.SupplierSearchOut, error) {
	ch := make(chan *pb.SupplierSearchResponse)
	chErr := make(chan error)

	ctxCli, cancel := context.WithTimeout(ctx, DefaultClientServiceTimeout)
	defer cancel()

	go func() {
		defer close(ch)
		defer close(chErr)
		
		pbReq := &pb.SupplierSearchRequest{
			Name:    in.Name,
			Address: in.Address,
			Status:  int32(in.Status),
			NearLat: in.Lat,
			NearLon: in.Lon,
			Limit:   in.Limit,
			Offset:  in.Offset,
		}

		response, err := c.client.SearchGrpc(ctxCli, pbReq)
		if err != nil {
			chErr <- err
			return
		}
		ch <- response
	}()

	info := "client grpc supplier service supplier search items"
	items, err := httptools.SelectChannels[pb.SupplierSearchResponse](ctx, ch, chErr, info, in, c.logger)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return models.ConvertToSupplierSearchOut(items), nil
}

func (c *supplierClientGrpc) Item(ctx context.Context, id int64) (*models.SupplierOut, error) {
	ch := make(chan *pb.SupplierResponse)
	chErr := make(chan error)

	var timeout time.Duration
	if deadline, ok := ctx.Deadline(); ok {
		timeout = time.Until(deadline) - DefaultDiffTimeout
	} else {
		timeout = DefaultClientServiceTimeout
	}

	ctxCli, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	go func() {
		defer close(ch)
		defer close(chErr)
		
		response, err := c.client.ItemGrpc(ctxCli, &pb.SupplierItemRequest{Id: id})
		if err != nil {
			chErr <- err
			return
		}
		ch <- response
	}()

	info := "client grpc supplier service supplier get item"
	item, err := httptools.SelectChannels[pb.SupplierResponse](ctx, ch, chErr, info, id, c.logger)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return models.ConvertToSupplierOut(item), nil
}

func (c *supplierClientGrpc) Create(ctx context.Context, in *models.SupplierCreateIn) (*models.SupplierOut, error) {
	ch := make(chan *pb.SupplierResponse)
	chErr := make(chan error)

	ctxCli, cancel := context.WithTimeout(ctx, DefaultClientServiceTimeout)
	defer cancel()

	go func() {
		defer close(ch)
		defer close(chErr)
		
		pbReq := &pb.SupplierCreateRequest{
			Name:        in.Name,
			Address:     in.Address,
			Phone1:      in.Phone1,
			Phone2:      in.Phone2,
			Lat:         in.Lat,
			Lon:         in.Lon,
			Status:      int32(in.Status),
			Description: in.Description,
			CreatedBy:   in.CreatedBy,
		}

		response, err := c.client.CreateGrpc(ctxCli, pbReq)
		if err != nil {
			chErr <- err
			return
		}
		ch <- response
	}()

	info := "client grpc supplier service supplier create item"
	item, err := httptools.SelectChannels[pb.SupplierResponse](ctx, ch, chErr, info, in, c.logger)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return models.ConvertToSupplierOut(item), nil
}

func (c *supplierClientGrpc) Update(ctx context.Context, in *models.SupplierUpdateIn) (*models.SupplierOut, error) {
	ch := make(chan *pb.SupplierResponse)
	chErr := make(chan error)

	ctxCli, cancel := context.WithTimeout(ctx, DefaultClientServiceTimeout)
	defer cancel()

	go func() {
		defer close(ch)
		defer close(chErr)
		
		pbReq := &pb.SupplierUpdateRequest{
			Id:          in.Id,
			Name:        in.Name,
			Address:     in.Address,
			Phone1:      in.Phone1,
			Phone2:      in.Phone2,
			Lat:         in.Lat,
			Lon:         in.Lon,
			Status:      int32(in.Status),
			Description: in.Description,
			UpdatedBy:   in.UpdatedBy,
		}

		response, err := c.client.UpdateGrpc(ctxCli, pbReq)
		if err != nil {
			chErr <- err
			return
		}
		ch <- response
	}()

	info := "client grpc supplier service supplier update item"
	item, err := httptools.SelectChannels[pb.SupplierResponse](ctx, ch, chErr, info, in, c.logger)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return models.ConvertToSupplierOut(item), nil
}

func (c *supplierClientGrpc) Delete(ctx context.Context, in *models.SupplierDeleteIn) (*models.SupplierDeleteOut, error) {
	ch := make(chan *pb.SupplierDeleteResponse)
	chErr := make(chan error)

	ctxCli, cancel := context.WithTimeout(ctx, DefaultClientServiceTimeout)
	defer cancel()

	go func() {
		defer close(ch)
		defer close(chErr)
		
		pbReq := &pb.SupplierDeleteRequest{
			Id:        in.Id,
			DeletedBy: in.DeletedBy,
		}

		response, err := c.client.DeleteGrpc(ctxCli, pbReq)
		if err != nil {
			chErr <- err
			return
		}
		ch <- response
	}()

	info := "client grpc supplier service supplier delete item"
	item, err := httptools.SelectChannels[pb.SupplierDeleteResponse](ctx, ch, chErr, info, in, c.logger)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return models.ConvertToSupplierDeleteOut(item), nil
}
