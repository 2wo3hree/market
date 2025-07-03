package run

import (
	"fmt"

	"go.uber.org/zap"

	"github.com/streadway/amqp"

	"notification/config"
	"notification/internal/provider"
	"notification/internal/pubsub_service/rabbitmq"
	internal "notification/internal/service"
)

// NewAppAuth - конструктор auth приложения
func NewAppAuth(conf config.AppConfNotify, logger *zap.Logger) *AppNotify {
	return &AppNotify{
		conf:   conf,
		logger: logger,
	}
}

// Bootstrap - инициализация приложения
func (s *AppNotify) Bootstrap() {
	// инициализация емейл провайдера
	email := provider.NewEmail(s.conf.EmailProvider.Email, s.logger)

	// инициализация очереди rabbitmq
	url := fmt.Sprintf("amqp://%s:%s@%s:%s/",
		s.conf.MQ.NameMQ,
		s.conf.MQ.Password,
		s.conf.MQ.Host,
		s.conf.MQ.Port,
	)
	conn, err := amqp.Dial(url)
	if err != nil {
		s.logger.Error("error to connection RabbitMQ: ", zap.Error(err))
	}

	mq, err := rabbitmq.NewRabbitMQ(conn)
	if err != nil {
		s.logger.Error("error to new rabbbitMQ: ", zap.Error(err))
	}

	s.logger.Info("Connected to RabbitMQ successfully")

	// инициализация сервиса нотификации
	notifyEmail := internal.NewNotify(s.conf, email, s.logger, mq)

	// инициализация Subscribe и ожидание получения сообщения
	notifyEmail.WaitMessage()
	return
}
