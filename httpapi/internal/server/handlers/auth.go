package handlers

import (
	"context"
	"time"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"

	validate "github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/market/tools/pkg/godecoder"
	errors "github.com/market/tools/pkg/helpers"
	"github.com/market/tools/pkg/httptools"

	"httpapi/internal/clients/service/auth"
	"httpapi/internal/dto"
	"httpapi/internal/models"
	"httpapi/internal/tools"
)

// AuthHandlers handlers для взаимодействия auth api
type AuthHandlers struct {
	godecoder.Decoder
	service   auth.UserServices
	timeout   time.Duration
	logger    *zap.Logger
	validator *validate.Validate
}

// NewAuthHandlers - AuthHandlers конструктор
func NewAuthHandlers(decoder godecoder.Decoder, authService auth.UserServices, timeout time.Duration, logger *zap.Logger, validator *validate.Validate) *AuthHandlers {

	ts := timeout
	if ts.Seconds() == 0 {
		ts = tools.DefaultHandlersTimeout
	}
	return &AuthHandlers{
		Decoder:   decoder,
		service:   authService,
		timeout:   ts,
		logger:    logger,
		validator: validator,
	}
}

// Search - возвращает список пользователей по фильтру

// @Summary		returns list of users
// @Description	request to find users by filter
// @ID			user-user-search
// @Tags 		User
// @Accept		json
// @Produce		json
// @Param		req		body		dto.SearchUsersRequest		true	"request filter"
// @Success		200		{object}	dto.UsersResponse					"Success"
// @Failure		400		{object}	httptools.Response					"Bad request"
// @Failure		404		{object}	httptools.Response					"Not found"
// @Failure		500		{object}	httptools.Response					"Internal error"
// @Router			/v1/auth/user/search/	[post]
func (rr *AuthHandlers) Search(c *fiber.Ctx) (any, error) {
	info := "auth users search"

	var req dto.SearchUsersRequest
	if err := rr.FiberDecode(c, &req); err != nil {
		code, errFinal := errors.Require(info, err, req, rr.logger)
		return httptools.NewItemsResponse(dto.NewUser, nil, code), errFinal
	}

	if !req.IsValid() {
		code, errFinal := errors.Require(info, errors.New(errors.StatusInvalidArgumentError), req, rr.logger)
		return httptools.NewItemsResponse(dto.NewUser, nil, code), errFinal
	}

	ctx, cancel := context.WithTimeout(c.Context(), rr.timeout)
	defer cancel()

	result, err := rr.service.Search(ctx, req.ToModel())
	if err != nil {
		code, errFinal := errors.Require(info, err, req, rr.logger)
		return httptools.NewItemsResponse(dto.NewUser, nil, code), errFinal
	}

	return httptools.NewItemsResponse(dto.NewUser, result.Data, errors.NoError), nil
}

// Item - возвращает пользователя по id

// @Summary		returns a user by id
// @Description	request to find a user
// @ID			user-user-item
// @Tags 		User
// @Accept		json
// @Produce		json
// @Param		id		path		int 						true	"user id"
// @Success		200		{object}	dto.UserResponse					"Success"
// @Failure		400		{object}	httptools.Response					"Bad request"
// @Failure		404		{object}	httptools.Response					"Not found"
// @Failure		500		{object}	httptools.Response					"Internal error"
// @Router			/v1/auth/user/{id}	[get]
func (rr *AuthHandlers) Item(c *fiber.Ctx) (any, error) {
	info := "auth users item"

	id, err := c.ParamsInt("id")
	if err != nil {
		code, errFinal := errors.Require(info, err, id, rr.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	if id == 0 {
		code, errFinal := errors.Require(info, errors.New(errors.StatusInvalidArgumentError), id, rr.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	ctx, cancel := context.WithTimeout(c.Context(), rr.timeout)
	defer cancel()

	item, err := rr.service.Item(ctx, int64(id))
	if err != nil {
		code, errFinal := errors.Require(info, err, id, rr.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	return httptools.NewItemResponse(dto.NewUser(item), 0), nil
}

// Create - создает пользователя

// @Summary		create a user
// @Description	request to create a user
// @ID			user-user-create
// @Tags 		User
// @Accept		json
// @Produce		json
// @Param		req		body		dto.UserRequest 			true	"user info"
// @Success		200		{object}	dto.UserResponse					"Success"
// @Failure		400		{object}	httptools.Response					"Bad request"
// @Failure		404		{object}	httptools.Response					"Not found"
// @Failure		500		{object}	httptools.Response					"Internal error"
// @Router			/v1/auth/user/	[put]
func (rr *AuthHandlers) Create(c *fiber.Ctx) (any, error) {
	info := "auth users create"

	var req dto.UserRequest
	if err := rr.FiberDecode(c, &req); err != nil {
		code, errFinal := errors.Require(info, err, req, rr.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	// TODO: add permissions check
	//user, err := tools.GetUserInfoFromCtx(c)
	//if err != nil {
	//	code, errFinal := errors.Require(info, err, user, h.logger)
	//		return httptools.NewItemResponse(nil, code), errFinal
	//}

	if err := req.IsValid(rr.validator); err != nil {
		code, errFinal := errors.Require(info, errors.New(errors.StatusInvalidArgumentError), req, rr.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	ctx, cancel := context.WithTimeout(c.Context(), rr.timeout)
	defer cancel()

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		code, errFinal := errors.Require(info, err, string(hashedPassword), rr.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}
	data := req.ToModel(string(hashedPassword))

	// TODO: remove hard code
	//data.CreatedBy=int(user.Id)
	data.CreatedBy = 1

	item, err := rr.service.Create(ctx, data)
	if err != nil {
		code, errFinal := errors.Require(info, err, data, rr.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	return httptools.NewItemResponse(dto.NewUser(item), errors.NoError), nil
}

// Update - обновляет пользователя

// @Summary		update a user
// @Description	request to update a user
// @ID			user-user-update
// @Tags 		User
// @Accept		json
// @Produce		json
// @Param		id		path		int    						true	"user id"
// @Param		req		body		dto.UserRequest 			true	"user info"
// @Success		200		{object}	dto.UserResponse					"Success"
// @Failure		400		{object}	httptools.Response					"Bad request"
// @Failure		404		{object}	httptools.Response					"Not found"
// @Failure		500		{object}	httptools.Response					"Internal error"
// @Router			/v1/auth/user/{id}	[put]
func (rr *AuthHandlers) Update(c *fiber.Ctx) (any, error) {
	info := "auth users update"

	id, err := c.ParamsInt("id")
	if err != nil {
		code, errFinal := errors.Require(info, err, id, rr.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	var req dto.UserRequest
	if err := rr.FiberDecode(c, &req); err != nil {
		code, errFinal := errors.Require(info, err, req, rr.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	ctx, cancel := context.WithTimeout(c.Context(), rr.timeout)
	defer cancel()

	user, err := rr.service.Item(ctx, int64(id))
	if err != nil {
		code, errFinal := errors.Require(info, err, id, rr.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	// TODO: add permissions verification
	//user, err := tools.GetUserInfoFromCtx(c)
	//if err != nil {
	//	code, errFinal := errors.Require(info, err, user, h.logger)
	//		return httptools.NewItemResponse(nil, code), errFinal
	//}

	var data *models.UserUpdateIn
	if req.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			code, errFinal := errors.Require(info, err, user, rr.logger)
			return httptools.NewItemResponse(nil, code), errFinal
		}
		// TODO: remove hard code
		//data.UpdatedBy=int(user.Id)
		data = req.ConvertForUpdate(user, 1, string(hashedPassword))
	} else {
		data = req.ConvertForUpdate(user, 1, "")
	}

	item, err := rr.service.Update(ctx, data)
	if err != nil {
		code, errFinal := errors.Require(info, err, data, rr.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	return httptools.NewItemResponse(dto.NewUser(item), errors.NoError), nil
}

// Delete - удаляет пользователя

// @Summary		delete a user
// @Description	request to delete a user
// @ID			user-user-delete
// @Tags 		User
// @Accept		json
// @Produce		json
// @Param		id		path		int    						true	"user id"
// @Success		200		{object}	httptools.SuccessResponse			"Success"
// @Failure		400		{object}	httptools.Response					"Bad request"
// @Failure		404		{object}	httptools.Response					"Not found"
// @Failure		500		{object}	httptools.Response					"Internal error"
// @Router			/v1/auth/user/{id}	[delete]
func (rr *AuthHandlers) Delete(c *fiber.Ctx) (any, error) {
	info := "auth users delete"

	id, err := c.ParamsInt("id")
	if err != nil {
		code, errFinal := errors.Require(info, err, id, rr.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}
	// TODO: add permissions verification
	//user, err := tools.GetUserInfoFromCtx(c)
	//if err != nil {
	//	code, errFinal := errors.Require(info, err, user, h.logger)
	//		return httptools.NewItemResponse(nil, code), errFinal
	//}

	ctx, cancel := context.WithTimeout(c.Context(), rr.timeout)
	defer cancel()

	// TODO: remove hard code
	//data.DeletedBy=int(user.Id)
	deletedBy := int64(1)

	deletedAt, err := rr.service.Delete(ctx, models.ConvertToUserDeleteIn(deletedBy, id))
	if err != nil {
		_, errFinal := errors.Require(info, err, id, rr.logger)
		return httptools.NewSuccessResponse(deletedAt != nil), errFinal
	}

	return httptools.NewSuccessResponse(deletedAt != nil), nil
}
