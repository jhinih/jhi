package postgresqlx

import (
	"fmt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"jhi/src/internal/config"
	"jhi/src/pkg/database"
)

type Postgresql struct {
	db *gorm.DB
}

// InitDataBase 初始化 PostgreSQL 连接
func (p *Postgresql) InitDataBase(cfg config.Config) (*gorm.DB, error) {
	dsn := p.GetDataBaseDsn(cfg)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent), // 生产环境可改为 Silent
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect postgres: %w", err)
	}

	// 设置连接池
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(0) // 不限制连接复用时间

	p.db = db
	return db, nil
}

// GetDataBaseDsn 构建 PostgreSQL DSN
func (p *Postgresql) GetDataBaseDsn(cfg config.Config) string {
	pg := cfg.DB.PostgreSQL
	// host=localhost user=gorm password=gorm dbname=gorm port=9920 sslmode=disable TimeZone=Asia/Shanghai
	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=disable TimeZone=Asia/Shanghai",
		pg.Host,
		pg.Username,
		pg.Password,
		pg.Database,
		pg.Port,
	)
}

func NewPostgresql() database.DataBase {
	return &Postgresql{}
}
