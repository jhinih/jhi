package mysqlx

import (
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"jhi/src/internal/config"
	"jhi/src/pkg/database"
)

type Mysql struct {
}

// InitDataBases 初始化
func (m *Mysql) InitDataBase(config config.Config) (*gorm.DB, error) {
	dsn := m.GetDataBaseDsn(config)
	db, err := gorm.Open(mysql.Open(dsn))
	if err != nil {
		return nil, err
	}
	return db, nil
}
func (m *Mysql) GetDataBaseDsn(config config.Config) string {
	return config.DB.MySQL.Dsn
}
func NewMySql() database.DataBase {
	return &Mysql{}
}
