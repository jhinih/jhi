package rabbitmqUtils

import (
	"github.com/streadway/amqp"
	"jhi/src/global"
	"log"
)

func RabbitMQChannel() *amqp.Channel {
	ch, err := global.RabbitMQ.Channel()
	if err != nil {
		log.Fatalf("无法打开通道: %v", err)
	}
	return ch
}
