package model

import (
	"gorm.io/gorm"
	"time"
)

// CommonModel 标准四字段 + 软删除
type CommonModel struct {
	ID        int64          `gorm:"primaryKey;column:id;type:bigint"`
	CreatedAt time.Time      `gorm:"column:created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index;column:deleted_at"`
}

// TimeModel 使用时间戳整数代替 time.Time（前端友好）
type TimeModel struct {
	CreatedTime int64 `gorm:"column:created_time;type:bigint"`
	UpdatedTime int64 `gorm:"column:updated_time;type:bigint"`
}

// BeforeCreate 创建时自动设置时间戳
func (b *TimeModel) BeforeCreate(tx *gorm.DB) error {
	now := time.Now().UnixMilli()
	b.CreatedTime = now
	b.UpdatedTime = now // 创建时 updated = created
	return nil
}

// BeforeUpdate 更新时自动刷新 UpdatedTime
func (b *TimeModel) BeforeUpdate(tx *gorm.DB) error {
	b.UpdatedTime = time.Now().UnixMilli()
	return nil
}
