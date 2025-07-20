package stores

import (
	"context"
	models "httpapi/internal/models/store"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"

	"github.com/market/tools/pkg/httptools"
	pb "github.com/market/tools/pkg/store/grpc/gen/store"
)

// storeClientGrpc структура GRPC-клиента (третья конкретная фабрика)
type storeClientGrpc struct {
	pb.StoreGrpcClient
	logger *zap.Logger
}

func NewStoreClientGrpc(clientConn grpc.ClientConnInterface, logger *zap.Logger) StoreServices {
	return &storeClientGrpc{
		StoreGrpcClient: pb.NewStoreGrpcClient(clientConn),
		logger:          logger,
	}
}

func (s *storeClientGrpc) Search(ctx context.Context, in *models.StoreSearchIn) (*models.StoreSearchOut, error) {
	ch := make(chan *pb.StoreSearchResponse)
	chErr := make(chan error)

	ctxCli, cancel := context.WithTimeout(ctx, DefaultClientServiceTimeout)
	defer cancel()

	go func() {
		defer close(ch)
		defer close(chErr)
		response, err := s.SearchGrpc(ctxCli, in.ToPbModel())

		if err != nil {
			chErr <- err
			return
		}
		ch <- response
	}()

	info := "client grpc store service stores search items"
	items, err := httptools.SelectChannels[pb.StoreSearchResponse](ctx, ch, chErr, info, in, s.logger)

	return models.ConvertToStoreSearchOut(items), err
}

func (s *storeClientGrpc) Item(ctx context.Context, in int64) (*models.StoreOut, error) {
	ch := make(chan *pb.StoreResponse)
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
		response, err := s.ItemGrpc(ctxCli, &pb.StoreItemRequest{Id: in})

		if err != nil {
			chErr <- err
			return
		}
		ch <- response
	}()

	info := "client grpc store service stores get item"
	item, err := httptools.SelectChannels[pb.StoreResponse](ctx, ch, chErr, info, in, s.logger)

	return models.ConvertToStoreOut(item), err
}

func (s *storeClientGrpc) Create(ctx context.Context, in *models.StoreCreateIn) (*models.StoreOut, error) {
	ch := make(chan *pb.StoreResponse)
	chErr := make(chan error)

	ctxCli, cancel := context.WithTimeout(ctx, DefaultClientServiceTimeout)
	defer cancel()

	go func() {
		defer close(ch)
		defer close(chErr)
		response, err := s.CreateGrpc(ctxCli, in.ToPbModel())

		if err != nil {
			chErr <- err
			return
		}
		ch <- response
	}()

	info := "client grpc catalog service category create item"
	item, err := httptools.SelectChannels[pb.StoreResponse](ctx, ch, chErr, info, in, s.logger)

	return models.ConvertToStoreOut(item), err
}

func (s *storeClientGrpc) Update(ctx context.Context, in *models.StoreUpdateIn) (*models.StoreOut, error) {

	ch := make(chan *pb.StoreResponse)
	chErr := make(chan error)

	ctxCli, cancel := context.WithTimeout(ctx, DefaultClientServiceTimeout)
	defer cancel()

	go func() {
		defer close(ch)
		defer close(chErr)
		response, err := s.UpdateGrpc(ctxCli, in.ToPbModel())

		if err != nil {
			chErr <- err
			return
		}
		ch <- response
	}()

	info := "client grpc store service stores update item"
	item, err := httptools.SelectChannels[pb.StoreResponse](ctx, ch, chErr, info, in, s.logger)

	return models.ConvertToStoreOut(item), err
}
func (s *storeClientGrpc) Delete(ctx context.Context, in *models.StoreDeleteIn) (*models.StoreDeleteOut, error) {
	ch := make(chan *pb.StoreDeleteResponse)
	chErr := make(chan error)

	ctxCli, cancel := context.WithTimeout(ctx, DefaultClientServiceTimeout)
	defer cancel()

	go func() {
		defer close(ch)
		defer close(chErr)
		response, err := s.DeleteGrpc(ctxCli, in.ToPbModel())

		if err != nil {
			chErr <- err
			return
		}
		ch <- response
	}()

	info := "client grpc store service stores delete item"
	item, err := httptools.SelectChannels[pb.StoreDeleteResponse](ctx, ch, chErr, info, in, s.logger)

	return models.ConvertToStoreDeleteOut(item), err
}
