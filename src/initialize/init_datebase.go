package initialize

import (
	"fmt"
	"jhi/src/global"
	"jhi/src/internal/config"
	"jhi/src/pkg/database"
	"jhi/src/pkg/mysqlx"
	"jhi/src/pkg/postgresqlx"
	"jhi/src/pkg/redisx"
)

func InitDataBase(config config.Config) {
	for _, name := range config.DB.Driver {
		switch name {
		case "mysql":
			database.InitDataBases(mysqlx.NewMySql(), config)
		case "postgresql":
			database.InitDataBases(postgresqlx.NewPostgresql(), config)
		case "milvus":
			fmt.Println("milvus启动")
			continue
		default:
		}
	}
	if config.App.Env != "pro" {
		err := global.DB.AutoMigrate()
		if err != nil {
		}
	}
}
func InitRedis(config config.Config) {
	if config.Redis.Enable {
		var err error
		global.Rdb, err = redisx.GetRedisClient(config)
		if err != nil {
		}
	} else {
	}
}
