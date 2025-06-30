package main

import (
	"os"

	"github.com/joho/godotenv"

	"notification/config"
	"notification/logs"
	"notification/run"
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
