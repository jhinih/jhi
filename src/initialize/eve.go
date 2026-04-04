package initialize

import (
	"jhi/src/global"
	"runtime"
)

func Eve() {
	errRedis := global.Rdb.Close()
	if errRedis != nil {

	}

	sqlDB, _ := global.DB.DB()
	errDB := sqlDB.Close()
	if errDB != nil {

	}

	//if global.RabbitMQ != nil {
	//	if err := global.RabbitMQ.Close(); err != nil {
	//
	//	}
	//}
	runtime.GC()
	if errDB == nil && errRedis == nil {

	}
}
