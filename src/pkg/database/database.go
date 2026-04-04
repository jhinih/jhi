package database

import (
	"gorm.io/gorm"
	"jhi/src/global"
	"jhi/src/internal/config"
)

type DataBase interface {
	GetDataBaseDsn(config config.Config) string
	InitDataBase(config config.Config) (*gorm.DB, error)
}

func InitDataBases(base DataBase, config config.Config) {
	var err error
	global.DB, err = base.InitDataBase(config)
	if err != nil {
		return
	}
	////对该数据库注册 hook
	//logic.RegisterHook(global.DB)
	return
}
