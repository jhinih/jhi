package global

import (
	"context"
	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/elastic/go-elasticsearch/v9"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
	"github.com/streadway/amqp"
	"gorm.io/gorm"
	"jhi/src/internal/config"
	"jhi/src/utils/snowflakeUtils"
)

var (
	Log *logrus.Logger // 全局日志实例，InitLogger 后可用

	Path     string
	DB       *gorm.DB
	Rdb      *redis.Client
	Config   *config.Config
	RabbitMQ *amqp.Connection
	ESClient *elasticsearch.Client
	//
	SnowflakeNode *snowflakeUtils.Node // 默认雪花ID生成节点
)

var (
	OssClient *oss.Client
	OssBucket *oss.Bucket
)
var ctxStop, cancelStop = context.WithCancel(context.Background())

func CtxDone() <-chan struct{} { return ctxStop.Done() }
func Stop()                    { cancelStop() }
