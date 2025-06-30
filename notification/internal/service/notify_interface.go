package service

import (
	"time"

	"go.uber.org/zap"

	"notification/config"
	"notification/internal/infrastructure/errors"
	"notification/internal/provider"
	"notification/internal/pubsub_service/queue"
)

//go:generate mockery --name Notifier

type Notifier interface {
	Push(in PushIn) PushOut
	WaitMessage()
}

type Notify struct {
	conf   config.AppConfNotify
	email  provider.Sender
	logger *zap.Logger
	mq     queue.MessageQueuer
}

func NewNotify(conf config.AppConfNotify, email provider.Sender, logger *zap.Logger, mq queue.MessageQueuer) Notifier {
	return &Notify{email: email, conf: conf, logger: logger, mq: mq}
}

func (n *Notify) Push(in PushIn) PushOut {
	err := n.email.Send(provider.SendIn{
		To:    in.Identifier,
		From:  n.conf.EmailProvider.Email.From,
		Title: in.Title,
		Type:  provider.TextPlain,
		Data:  in.Data,
	})
	if err != nil {
		n.logger.Error("send email err", zap.Error(err))
		return PushOut{
			ErrorCode: errors.NotifyEmailSendErr,
		}
	}

	return PushOut{}
}

const (
	PushEmail = iota + 1
	PushPhone
)

type PushIn struct {
	Identifier string
	Type       int
	Title      string
	Data       []byte
	Options    []interface{}
}

type PushOut struct {
	ErrorCode int
}

func (n *Notify) WaitMessage() {
	// ожидание создания очереди producer ом
	time.Sleep(2 * time.Minute)
	messages, err := n.mq.Subscribe(n.conf.MQ.Name)
	if err != nil {
		n.logger.Info("Subscribe error: the producer will be connected to the network later")
	} else {
		n.logger.Info("Subscribe: the producer connected")
	}

	for {
		select {
		case msg := <-messages:
			err = n.mq.Ack(&msg)
			if err != nil {
				n.logger.Error("error message from notify app: ", zap.Error(err))
			}
			limitExceed := "Достигнут разрешённый лимит запросов в минуту. Повторите запрос позже "

			n.Push(PushIn{
				Identifier: string(msg.Data),
				Title:      "Превышение лимита",
				Data:       []byte(limitExceed),
			})
		default:
			time.Sleep(1 * time.Second)
		}
	}
}
