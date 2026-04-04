package mq

import (
	"jhi/src/global"
	"jhi/src/internal/config"
)

type MQ interface {
	InitMQ(config config.Config) error
	Push(exchange, key string, task interface{}) error
	Consume(queue string, handler func(msg []byte) error) error // ← 新增
	Close() error
}

func InitMQ(mq MQ, config config.Config) {
	var err error
	err = mq.InitMQ(config)
	if err != nil {
		global.Log.Fatalf("无法初始化消息队列 %v", err)
		return
	}
	global.Log.Infof("初始化消息队列成功！")
	return
}
