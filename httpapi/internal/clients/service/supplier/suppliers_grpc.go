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

// suppliersClientGrpc структура GRPC-клиента (третья конкретная фабрика)
type suppliersClientGrpc struct {
	pb.SupplierSuppliersGrpcClient
	logger *zap.Logger
}

func NewSupplierClientGrpc(clientConn grpc.ClientConnInterface, logger *zap.Logger) SuppliersServices {
	return &suppliersClientGrpc{
		SupplierSuppliersGrpcClient: pb.NewSupplierSuppliersGrpcClient(clientConn),
		logger:                    logger,
	}
}

func (c *suppliersClientGrpc) Search(ctx context.Context, in *models.SuppliersSearchIn) (*models.SuppliersSearchOut, error) {
	ch := make(chan *pb.SuppliersSearchResponse)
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

	info := "client grpc supplier service suppliers search items"
	items, err := httptools.SelectChannels[pb.SuppliersSearchResponse](ctx, ch, chErr, info, in, c.logger)

	return models.ConvertToSuppliersSearchOut(items), err
}

func (c *suppliersClientGrpc) Item(ctx context.Context, in int64) (*models.SuppliersOut, error) {
	ch := make(chan *pb.SuppliersResponse)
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
		response, err := c.ItemGrpc(ctxCli, &pb.SuppliersItemRequest{Id: in})

		if err != nil {
			chErr <- err
			return
		}
		ch <- response
		return
	}()

	info := "client grpc supplier service suppliers get item"
	item, err := httptools.SelectChannels[pb.SuppliersResponse](ctx, ch, chErr, info, in, c.logger)

	return models.ConvertToSuppliersOut(item), err
}

func (c *suppliersClientGrpc) Create(ctx context.Context, in *models.SuppliersCreateIn) (*models.SuppliersOut, error) {
	ch := make(chan *pb.SuppliersResponse)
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

	info := "client grpc supplier service suppliers create item"
	item, err := httptools.SelectChannels[pb.SuppliersResponse](ctx, ch, chErr, info, in, c.logger)

	return models.ConvertToSuppliersOut(item), err
}

func (c *suppliersClientGrpc) Update(ctx context.Context, in *models.SuppliersUpdateIn) (*models.SuppliersOut, error) {
	ch := make(chan *pb.SuppliersResponse)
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

	info := "client grpc supplier service suppliers update item"
	item, err := httptools.SelectChannels[pb.SuppliersResponse](ctx, ch, chErr, info, in, c.logger)

	return models.ConvertToSuppliersOut(item), err
}

func (c *suppliersClientGrpc) Delete(ctx context.Context, in *models.SuppliersDeleteIn) (*models.SuppliersDeleteOut, error) {
	ch := make(chan *pb.SuppliersDeleteResponse)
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

	info := "client grpc supplier service suppliers delete item"
	item, err := httptools.SelectChannels[pb.SuppliersDeleteResponse](ctx, ch, chErr, info, in, c.logger)

	return models.ConvertToSuppliersDeleteOut(item), err
}
