package payment

import (
	"context"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"

	"github.com/market/tools/pkg/httptools"
	pb "github.com/market/tools/pkg/payment/grpc/gen"

	"httpapi/internal/models"
)

// paymentMethodClientGrpc структура GRPC-клиента для payment
type paymentMethodClientGrpc struct {
	pb.PaymentMethodGrpcClient
	logger *zap.Logger
}

func NewPaymentMethodClientGrpc(clientConn grpc.ClientConnInterface, logger *zap.Logger) PaymentMethodServiceInterface {
	return &paymentMethodClientGrpc{
		PaymentMethodGrpcClient: pb.NewPaymentMethodGrpcClient(clientConn),
		logger:                  logger,
	}
}

func (c *paymentMethodClientGrpc) Search(ctx context.Context, in *models.PaymentMethodSearchIn) (*models.PaymentMethodSearchOut, error) {
	ch := make(chan *pb.PaymentMethodSearchResponse)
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

	info := "client grpc payment service payment method search items"
	items, err := httptools.SelectChannels[pb.PaymentMethodSearchResponse](ctx, ch, chErr, info, in, c.logger)

	return models.ConvertToPaymentMethodSearchOut(items), err
}

func (c *paymentMethodClientGrpc) Item(ctx context.Context, in int64) (*models.PaymentMethodOut, error) {
	ch := make(chan *pb.PaymentMethodResponse)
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
		response, err := c.ItemGrpc(ctxCli, &pb.PaymentMethodItemRequest{Id: in})

		if err != nil {
			chErr <- err
			return
		}
		ch <- response
		return
	}()

	info := "client grpc payment service payment method get item"
	item, err := httptools.SelectChannels[pb.PaymentMethodResponse](ctx, ch, chErr, info, in, c.logger)

	return models.ConvertToPaymentMethodOut(item), err
}

func (c *paymentMethodClientGrpc) Create(ctx context.Context, in *models.PaymentMethodCreateIn) (*models.PaymentMethodOut, error) {
	ch := make(chan *pb.PaymentMethodResponse)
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

	info := "client grpc payment service payment method create item"
	item, err := httptools.SelectChannels[pb.PaymentMethodResponse](ctx, ch, chErr, info, in, c.logger)

	return models.ConvertToPaymentMethodOut(item), err
}

func (c *paymentMethodClientGrpc) Update(ctx context.Context, in *models.PaymentMethodUpdateIn) (*models.PaymentMethodOut, error) {
	ch := make(chan *pb.PaymentMethodResponse)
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

	info := "client grpc payment service payment method update item"
	item, err := httptools.SelectChannels[pb.PaymentMethodResponse](ctx, ch, chErr, info, in, c.logger)

	return models.ConvertToPaymentMethodOut(item), err
}

func (c *paymentMethodClientGrpc) Delete(ctx context.Context, in *models.PaymentMethodDeleteIn) (*models.PaymentMethodDeleteOut, error) {
	ch := make(chan *pb.PaymentMethodDeleteResponse)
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

	info := "client grpc payment service payment method delete item"
	item, err := httptools.SelectChannels[pb.PaymentMethodDeleteResponse](ctx, ch, chErr, info, in, c.logger)

	return models.ConvertToPaymentMethodDeleteOut(item), err
}
