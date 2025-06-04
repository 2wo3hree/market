package catalog

import (
	"context"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"

	pb "github.com/market/tools/pkg/catalog/grpc/gen"
	"github.com/market/tools/pkg/httptools"

	"httpapi/internal/models"
)

// categoryClientGrpc структура GRPC-клиента (третья конкретная фабрика)
type categoryClientGrpc struct {
	pb.CatalogCategoryGrpcClient
	logger *zap.Logger
}

func NewCatalogClientGrpc(clientConn grpc.ClientConnInterface, logger *zap.Logger) CategoryServices {
	return &categoryClientGrpc{
		CatalogCategoryGrpcClient: pb.NewCatalogCategoryGrpcClient(clientConn),
		logger:                    logger,
	}
}

func (c *categoryClientGrpc) Search(ctx context.Context, in *models.CategorySearchIn) (*models.CategorySearchOut, error) {
	ch := make(chan *pb.CategorySearchResponse)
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

	info := "client grpc catalog service category search items"
	items, err := httptools.SelectChannels[pb.CategorySearchResponse](ctx, ch, chErr, info, in, c.logger)

	return models.ConvertToCategorySearchOut(items), err
}

func (c *categoryClientGrpc) Item(ctx context.Context, in int64) (*models.CategoryOut, error) {
	ch := make(chan *pb.CategoryResponse)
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
		response, err := c.ItemGrpc(ctxCli, &pb.CategoryItemRequest{Id: in})

		if err != nil {
			chErr <- err
			return
		}
		ch <- response
		return
	}()

	info := "client grpc catalog service category get item"
	item, err := httptools.SelectChannels[pb.CategoryResponse](ctx, ch, chErr, info, in, c.logger)

	return models.ConvertToCategoryOut(item), err
}

func (c *categoryClientGrpc) Create(ctx context.Context, in *models.CategoryCreateIn) (*models.CategoryOut, error) {
	ch := make(chan *pb.CategoryResponse)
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

	info := "client grpc catalog service category create item"
	item, err := httptools.SelectChannels[pb.CategoryResponse](ctx, ch, chErr, info, in, c.logger)

	return models.ConvertToCategoryOut(item), err
}

func (c *categoryClientGrpc) Update(ctx context.Context, in *models.CategoryUpdateIn) (*models.CategoryOut, error) {
	ch := make(chan *pb.CategoryResponse)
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

	info := "client grpc catalog service category update item"
	item, err := httptools.SelectChannels[pb.CategoryResponse](ctx, ch, chErr, info, in, c.logger)

	return models.ConvertToCategoryOut(item), err
}

func (c *categoryClientGrpc) Delete(ctx context.Context, in *models.CategoryDeleteIn) (*models.CategoryDeleteOut, error) {
	ch := make(chan *pb.CategoryDeleteResponse)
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

	info := "client grpc catalog service category delete item"
	item, err := httptools.SelectChannels[pb.CategoryDeleteResponse](ctx, ch, chErr, info, in, c.logger)

	return models.ConvertToCategoryDeleteOut(item), err
}
