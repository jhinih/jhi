package redisx

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
	"jhi/src/internal/config"
)

const (
	redisAddr = "%s:%d"
)

func GetRedisClient(config config.Config) (*redis.Client, error) {
	if !config.Redis.Enable {
		return nil, nil
	}
	client := redis.NewClient(&redis.Options{
		Network:         "",
		Addr:            fmt.Sprintf(redisAddr, config.Redis.Host, config.Redis.Port),
		Dialer:          nil,
		OnConnect:       nil,
		Username:        "",
		Password:        config.Redis.Password,
		DB:              config.Redis.DB,
		MaxRetries:      0,
		MinRetryBackoff: 0,
		MaxRetryBackoff: 0,
		DialTimeout:     0,
		ReadTimeout:     0,
		WriteTimeout:    0,
		PoolFIFO:        false,
		PoolSize:        1000,
		MinIdleConns:    1,
		PoolTimeout:     0,
		TLSConfig:       nil,
		Limiter:         nil,
	})
	if _, err := client.Ping(context.Background()).Result(); err != nil {
		return nil, err
	}
	return client, nil
}
