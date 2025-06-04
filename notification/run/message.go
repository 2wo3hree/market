package run

import (
	"go.uber.org/zap"
	"go_rpc/task4.3.1.1/api_notify/config"
)

// ApplicationNotify - интерфейс notify приложения
type ApplicationNotify interface {
	BootstraperNotify
}

// BootstraperNotify - интерфейс инициализации notify приложения
type BootstraperNotify interface {
	Bootstrap(options ...interface{})
}

// AppNotify - структура notify приложения
type AppNotify struct {
	conf   config.AppConfNotify
	logger *zap.Logger
}
