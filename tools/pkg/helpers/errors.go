package helpers

import (
	"fmt"
	"strings"

	"go.uber.org/zap"
)

const (
	StatusSuccess                 = ""
	StatusDatabaseBuildQueryError = "failed to build select query"
	StatusDatabaseMakeQueryError  = "make db query error in search"
	StatusDatabaseScanRecordError = "db read item record error"
	StatusItemNotFound            = "item not found"
	StatusDeadlineExceeded        = "context deadline exceeded"
	StatusInvalidArgumentError    = "invalid request argument"
	StatusForbiddenError          = "forbidden error"
	StatusUnauthorizedError       = "unauthorized user request"
	StatusInternalError           = "internal error"
	StatusOrderError              = "order error"
)

const (
	ProcessingError = 102

	NoContentError = 204
	PartialContent = 206
)

const NoError = 0

const (
	InvalidRequestDataError = 400 + iota
	UnauthorizedError
	PaymentRequiredError
	ForbiddenError
	NotFoundError
	DatabaseInternalError
)

const (
	RequestTimeoutError  = 408
	TooManyRequestsError = 429
)

const (
	InternalServerError       = 500
	InvalidConfigurationError = 501
	ServiceUnavailableError   = 503
)

// Wrap оборачивает ошибки для прокидывания наверх по стеку вызова
func Wrap(msg string, err error) error {
	return fmt.Errorf("%s: %w", msg, err)
}

// Wrapf параметризирование оборачивание ошибок
func Wrapf(err error, msg string, args ...any) error {
	return fmt.Errorf("%s: %w", fmt.Sprintf(msg, args...), err)
}

// New обертка для создания новых ошибок
func New(msg string, args ...any) error {
	return fmt.Errorf(msg, args...)
}

// Require обрабатывает и логирует ошибки в handlers
func Require(info string, err error, data any, logger *zap.Logger) (int, error) {
	switch {
	case strings.Contains(err.Error(), StatusDeadlineExceeded):
		logger.Error(info, zap.Int("error status code", RequestTimeoutError),
			zap.Error(err), zap.Any("data", data))
		return RequestTimeoutError, New(info, StatusDeadlineExceeded)

	case strings.Contains(err.Error(), StatusItemNotFound):
		logger.Error(info, zap.Int("error status code", NotFoundError),
			zap.Error(err), zap.Any("data", data))
		return NotFoundError, New(info, StatusItemNotFound)

	case strings.Contains(err.Error(), StatusInvalidArgumentError):
		logger.Error(info, zap.Int("error status code", InvalidRequestDataError),
			zap.Error(err), zap.Any("data", data))
		return InvalidRequestDataError, New(info, StatusInvalidArgumentError)

	case strings.Contains(err.Error(), StatusForbiddenError):
		logger.Error(info, zap.Int("error status code", ForbiddenError),
			zap.Error(err), zap.Any("data", data))
		return ForbiddenError, New(info, StatusForbiddenError)

	default:
		logger.Error(info, zap.Int("error status code", InternalServerError),
			zap.Error(err), zap.Any("data", data))
		return InternalServerError, Wrap(info, err)
	}
}
