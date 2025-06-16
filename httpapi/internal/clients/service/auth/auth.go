package auth

import (
	"context"
	"net/rpc"
	"time"

	"go.uber.org/zap"

	errors "github.com/market/tools/pkg/helpers"
	"github.com/market/tools/pkg/httptools"

	"httpapi/internal/models"
)

const DefaultHandlersTimeout = 5 * time.Second

// authUserService - сервис для работы аутентификации пользователей
type authUserService struct {
	client *rpc.Client
	logger *zap.Logger
}

// NewAuthClient - создает новый клиент для работы с сервисом аутентификации пользователей
func NewAuthClient(client *rpc.Client, logger *zap.Logger) UserServices {
	return &authUserService{
		client: client,
		logger: logger,
	}
}

// Search - ищет пользователей по заданным фильтрам
func (rr *authUserService) Search(ctx context.Context, in *models.UserSearchIn) (*models.UserSearchOut, error) {
	info := "client rpc auth service user search"
	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		rr.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	in.Timeout = time.Until(deadline) - DefaultDiffTimeout

	ch := make(chan *models.UserSearchOut)
	chErr := make(chan error)

	go func() {
		reply := new(models.UserSearchOut)
		err := rr.client.Call("UserService.Search", in, reply)

		if err != nil {
			chErr <- err
			close(chErr)
			return
		}
		ch <- reply
		close(ch)
		return
	}()

	return httptools.SelectChannels[models.UserSearchOut](ctx, ch, chErr, info, in, rr.logger)
}

// Item - получает пользователя по идентификатору
func (rr *authUserService) Item(ctx context.Context, id int64) (*models.UserOut, error) {
	info := "client rpc auth service user get item"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		rr.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Int64("id", id))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	timeout := time.Until(deadline) - DefaultDiffTimeout
	in := &models.UserItemIn{Id: id, Timeout: timeout}

	ch := make(chan *models.UserOut)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		reply := new(models.UserOut)
		err := rr.client.Call("UserService.Item", in, reply)
		if err != nil {
			chErr <- err
			return
		}
		ch <- reply
		return
	}()
	return httptools.SelectChannels[models.UserOut](ctx, ch, chErr, info, in, rr.logger)
}

// Create - создает пользователя
func (rr *authUserService) Create(ctx context.Context, in *models.UserCreateIn) (*models.UserOut, error) {
	info := "client rpc auth service user create item"
	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		rr.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	in.Timeout = time.Until(deadline) - DefaultDiffTimeout

	ch := make(chan *models.UserOut)
	chErr := make(chan error)
	defer close(ch)
	defer close(chErr)

	go func() {
		reply := new(models.UserOut)
		err := rr.client.Call("UserService.Create", in, reply)
		if err != nil {
			chErr <- err
			return
		}
		ch <- reply
		return
	}()

	return httptools.SelectChannels[models.UserOut](ctx, ch, chErr, info, in, rr.logger)
}

// Update - обновляет пользователя
func (rr *authUserService) Update(ctx context.Context, in *models.UserUpdateIn) (*models.UserOut, error) {
	info := "client rpc auth service user update item"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		rr.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	in.Timeout = time.Until(deadline) - DefaultDiffTimeout

	ch := make(chan *models.UserOut)
	chErr := make(chan error)
	defer close(ch)
	defer close(chErr)

	go func() {
		reply := new(models.UserOut)
		err := rr.client.Call("UserService.Update", in, reply)
		if err != nil {
			chErr <- err
			return
		}
		ch <- reply
		return
	}()

	return httptools.SelectChannels[models.UserOut](ctx, ch, chErr, info, in, rr.logger)
}

// Delete - удаляет пользователя
func (rr *authUserService) Delete(ctx context.Context, in *models.UserDeleteIn) (*models.UserDeleteOut, error) {
	info := "client rpc auth service user delete item"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		rr.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	in.Timeout = time.Until(deadline) - DefaultDiffTimeout

	ch := make(chan *models.UserDeleteOut)
	chErr := make(chan error)
	defer close(ch)
	defer close(chErr)

	go func() {
		reply := new(models.UserDeleteOut)
		err := rr.client.Call("UserService.Delete", in, reply)
		if err != nil {
			chErr <- err
			return
		}
		ch <- reply
		return
	}()

	return httptools.SelectChannels[models.UserDeleteOut](ctx, ch, chErr, info, in, rr.logger)
}
