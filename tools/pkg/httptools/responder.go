package httptools

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/market/tools/pkg/godecoder"
	errors "github.com/market/tools/pkg/helpers"
	"go.uber.org/zap"
)

type Responder interface {
	OutputJSONWrapper(callback func(c *fiber.Ctx) (any, error)) func(c *fiber.Ctx) error

	OutputErrorWrapper(c *fiber.Ctx, err error) error
}

type Respond struct {
	logger     *zap.Logger
	statusCode int
	godecoder.Decoder
}

func NewRespond(log *zap.Logger, decoder godecoder.Decoder) Responder {
	return &Respond{
		logger:  log,
		Decoder: decoder,
	}
}

// OutputJSONWrapper wrapper for response json
func (r *Respond) OutputJSONWrapper(callback func(c *fiber.Ctx) (any, error)) func(c *fiber.Ctx) error {
	return func(c *fiber.Ctx) error {

		res, err := callback(c)
		if err != nil {
			return r.OutputErrorWrapper(c, err)
		}

		c.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSONCharsetUTF8)
		c.Status(fiber.StatusOK)
		return r.Encode(c.Response().BodyWriter(), res)
	}
}

func (r *Respond) OutputErrorWrapper(c *fiber.Ctx, err error) error {
	c.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSONCharsetUTF8)

	switch {
	case strings.Contains(err.Error(), errors.StatusInvalidArgumentError):
		c.Status(fiber.StatusBadRequest)
		return r.Encode(c.Response().BodyWriter(), Response{Message: errors.StatusInvalidArgumentError})

	case strings.Contains(err.Error(), errors.StatusForbiddenError):
		c.Status(fiber.StatusForbidden)
		return r.Encode(c.Response().BodyWriter(), Response{Message: errors.StatusForbiddenError})
	case strings.Contains(err.Error(), errors.StatusOrderError):
		c.Status(fiber.StatusBadRequest)
		return r.Encode(c.Response().BodyWriter(), Response{Message: strings.TrimSpace(strings.TrimPrefix(err.Error(), errors.StatusOrderError))})
	case strings.Contains(err.Error(), errors.StatusUnauthorizedError):
		c.Status(fiber.StatusUnauthorized)
		return r.Encode(c.Response().BodyWriter(), Response{Message: errors.StatusUnauthorizedError})

	case strings.Contains(err.Error(), errors.StatusItemNotFound):
		c.Status(fiber.StatusNotFound)
		return r.Encode(c.Response().BodyWriter(), Response{Message: errors.StatusItemNotFound})

	case strings.Contains(err.Error(), errors.StatusDeadlineExceeded):
		c.Status(fiber.StatusRequestTimeout)
		return r.Encode(c.Response().BodyWriter(), Response{Message: errors.StatusDeadlineExceeded})

	default:
		c.Status(fiber.StatusInternalServerError)
		return r.Encode(c.Response().BodyWriter(), Response{Message: errors.StatusInternalError})
	}
}
