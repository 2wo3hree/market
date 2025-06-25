package services

import (
	"go.uber.org/zap"
)

func requestError(logger *zap.Logger, err error, in interface{}, info string) {
	logger.Warn(info, zap.String("error", err.Error()), zap.Any("request", in))

}
func notFoundError(logger *zap.Logger, err error, in interface{}, info string) {
	logger.Error(info, zap.String("error", "not found"), zap.Error(err), zap.Any("in", in))

}
func internalError(logger *zap.Logger, err error, info string, in interface{}) {
	logger.Error(info, zap.String("error", "internal"), zap.Error(err), zap.Any("in", in))

}
