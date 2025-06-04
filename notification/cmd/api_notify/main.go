package main

import (
	"github.com/joho/godotenv"
	"go_rpc/task4.3.1.1/api_notify/config"
	"go_rpc/task4.3.1.1/api_notify/logs"
	"go_rpc/task4.3.1.1/api_notify/run"
	"os"
)

func main() {
	// Загружаем переменные окружения из файла .env
	err := godotenv.Load()
	// Создаем конфигурацию приложения
	conf := config.NewAppConfNotify()
	// Создаем логгер
	logger := logs.NewLogger(conf, os.Stdout)
	if err != nil {
		logger.Fatal("error loading .env file")
	}
	// Инициализируем конфигурацию приложения с логгером
	conf.Init(logger)
	// Создаем инстанс приложения
	app := run.NewAppAuth(conf, logger)
	// Инициализируем приложение
	app.Bootstrap()
}
