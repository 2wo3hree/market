package services

import (
	"context"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	errors "github.com/market/tools/pkg/helpers"
	"github.com/market/tools/pkg/httptools"

	"auth/internal/models"
	"auth/internal/repository"
)

// UserService - структура сервиса для работы с пользователями
type UserService struct {
	repo   repository.UserRepository
	logger *zap.Logger
}

// NewUserService - конструктор сервиса для работы с пользователями
func NewUserService(repo repository.UserRepository, logger *zap.Logger) UserServices {
	return &UserService{
		repo:   repo,
		logger: logger,
	}
}

// Search - поиск пользователей по фильтру
func (rr *UserService) Search(in *models.UserSearchIn, out *models.UserSearchOut) error {
	info := "rpc user service user search items"

	if in == nil {
		rr.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctx := context.Background()
	realCtx, cancel := context.WithTimeout(ctx, in.Timeout-DiffTimeout)
	defer cancel()

	ch := make(chan *[]*models.User)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		res, err := rr.repo.Search(realCtx, in.ToFilter())
		if err != nil {
			chErr <- err
			return
		}
		ch <- &res
		return
	}()

	items, err := httptools.SelectChannels[[]*models.User](ctx, ch, chErr, info, in, rr.logger)
	*out = *models.ConvertUserToSearchOut(items)

	return err
}

// Item - получение пользователя по идентификатору
func (rr *UserService) Item(in *models.UserItemIn, out *models.UserOut) error {
	info := "rpc user service user get item"

	if in == nil {
		rr.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctx := context.Background()
	realCtx, cancel := context.WithTimeout(ctx, in.Timeout-DiffTimeout)
	defer cancel()

	ch := make(chan *models.User)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		res, err := rr.repo.Item(realCtx, in.Id)
		if err != nil {
			chErr <- err
			return
		}
		ch <- res
		return
	}()

	item, err := httptools.SelectChannels[models.User](ctx, ch, chErr, info, in, rr.logger)
	*out = *models.ConvertUserToOut(item)

	return err
}

// Create - создание пользователя
func (rr *UserService) Create(in *models.UserCreateIn, out *models.UserOut) error {
	info := "rpc user service user create item"

	if in == nil || in.Username == "" || in.CreatedBy == 0 {
		rr.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctx := context.Background()
	realCtx, cancel := context.WithTimeout(ctx, in.Timeout-DiffTimeout)
	defer cancel()

	ch := make(chan *models.User)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		res, err := rr.repo.Create(realCtx, in.ToModel())
		if err != nil {
			chErr <- err
			return
		}
		ch <- res
		return
	}()

	item, err := httptools.SelectChannels[models.User](ctx, ch, chErr, info, in, rr.logger)
	*out = *models.ConvertUserToOut(item)

	return err
}

// Update - обновление данных пользователя
func (rr *UserService) Update(in *models.UserUpdateIn, out *models.UserOut) error {
	info := "rpc user service user update item"

	if in == nil || in.UpdatedBy == 0 {
		rr.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctx := context.Background()
	realCtx, cancel := context.WithTimeout(ctx, in.Timeout-DiffTimeout)
	defer cancel()

	ch := make(chan *models.User)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		res, err := rr.repo.Update(realCtx, in.ToModel())
		if err != nil {
			chErr <- err
			return
		}
		ch <- res
		return
	}()

	item, err := httptools.SelectChannels[models.User](ctx, ch, chErr, info, in, rr.logger)
	*out = *models.ConvertUserToOut(item)

	return err
}

// Delete - удаление пользователя
func (rr *UserService) Delete(in *models.UserDeleteIn, out *models.UserDeleteOut) error {
	info := "rpc user service user delete item"

	if in == nil || in.Id == 0 || in.DeletedBy == 0 {
		rr.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctx := context.Background()
	realCtx, cancel := context.WithTimeout(ctx, in.Timeout-DiffTimeout)
	defer cancel()

	ch := make(chan *time.Time)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		res, err := rr.repo.Delete(realCtx, in.DeletedBy, in.Id)
		if err != nil {
			chErr <- err
			return
		}
		ch <- res
		return
	}()

	item, err := httptools.SelectChannels[time.Time](ctx, ch, chErr, info, in, rr.logger)
	*out = models.UserDeleteOut{Time: item}
	return err
}
