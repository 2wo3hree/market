package services

import (
	"go.uber.org/zap"
)

func requestError(logger *zap.Logger, err error, in interface{}, info string) {
	logger.Warn(info, zap.String("error", err.Error()), zap.Any("request", in))

}
