package supplier

import (
	"context"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"

	pb "github.com/market/tools/pkg/supplier/grpc/gen"
	"github.com/market/tools/pkg/httptools"

	"httpapi/internal/models"
)

// supplierClientGrpc структура GRPC-клиента (третья конкретная фабрика)
type supplierClientGrpc struct {
	pb.SupplierServiceGrpcClient
	logger *zap.Logger
}

func NewSupplierClientGrpc(clientConn grpc.ClientConnInterface, logger *zap.Logger) SupplierServices {
	return &supplierClientGrpc{
		SupplierServiceGrpcClient: pb.NewSupplierServiceGrpcClient(clientConn),
		logger:                    logger,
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
		response, err := c.SearchGrpc(ctxCli, in.ToPbModel())

		if err != nil {
			chErr <- err
			return
		}
		ch <- response
		return
	}()

	info := "client grpc supplier service supplier search items"
	items, err := httptools.SelectChannels[pb.SupplierSearchResponse](ctx, ch, chErr, info, in, c.logger)

	return models.ConvertToSupplierSearchOut(items), err
}

func (c *supplierClientGrpc) Item(ctx context.Context, in int64) (*models.SupplierOut, error) {
	ch := make(chan *pb.SupplierResponse)
	chErr := make(chan error)

	var timeout time.Duration
	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		timeout = DefaultClientServiceTimeout
	}
	timeout = time.Until(deadline) - DefaultDiffTimeout

	ctxCli, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	go func() {
		defer close(ch)
		defer close(chErr)
		response, err := c.ItemGrpc(ctxCli, &pb.SupplierItemRequest{Id: in})

		if err != nil {
			chErr <- err
			return
		}
		ch <- response
		return
	}()

	info := "client grpc supplier service supplier get item"
	item, err := httptools.SelectChannels[pb.SupplierResponse](ctx, ch, chErr, info, in, c.logger)

	return models.ConvertToSupplierOut(item), err
}

func (c *supplierClientGrpc) Create(ctx context.Context, in *models.SupplierCreateIn) (*models.SupplierOut, error) {
	ch := make(chan *pb.SupplierResponse)
	chErr := make(chan error)

	ctxCli, cancel := context.WithTimeout(ctx, DefaultClientServiceTimeout)
	defer cancel()

	go func() {
		defer close(ch)
		defer close(chErr)
		response, err := c.CreateGrpc(ctxCli, in.ToPbModel())

		if err != nil {
			chErr <- err
			return
		}
		ch <- response
		return
	}()

	info := "client grpc supplier service supplier create item"
	item, err := httptools.SelectChannels[pb.SupplierResponse](ctx, ch, chErr, info, in, c.logger)

	return models.ConvertToSupplierOut(item), err
}

func (c *supplierClientGrpc) Update(ctx context.Context, in *models.SupplierUpdateIn) (*models.SupplierOut, error) {
	ch := make(chan *pb.SupplierResponse)
	chErr := make(chan error)

	ctxCli, cancel := context.WithTimeout(ctx, DefaultClientServiceTimeout)
	defer cancel()

	go func() {
		defer close(ch)
		defer close(chErr)
		response, err := c.UpdateGrpc(ctxCli, in.ToPbModel())

		if err != nil {
			chErr <- err
			return
		}
		ch <- response
		return
	}()

	info := "client grpc supplier service supplier update item"
	item, err := httptools.SelectChannels[pb.SupplierResponse](ctx, ch, chErr, info, in, c.logger)

	return models.ConvertToSupplierOut(item), err
}

func (c *supplierClientGrpc) Delete(ctx context.Context, in *models.SupplierDeleteIn) (*models.SupplierDeleteOut, error) {
	ch := make(chan *pb.SupplierDeleteResponse)
	chErr := make(chan error)

	ctxCli, cancel := context.WithTimeout(ctx, DefaultClientServiceTimeout)
	defer cancel()

	go func() {
		defer close(ch)
		defer close(chErr)
		response, err := c.DeleteGrpc(ctxCli, in.ToPbModel())

		if err != nil {
			chErr <- err
			return
		}
		ch <- response
		return
	}()

	info := "client grpc supplier service supplier delete item"
	item, err := httptools.SelectChannels[pb.SupplierDeleteResponse](ctx, ch, chErr, info, in, c.logger)

	return models.ConvertToSupplierDeleteOut(item), err
}
