package models

import (
	"time"
)

// SensitiveWord 敏感词模型
type SensitiveWord struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Word        string    `gorm:"type:varchar(100);not null;uniqueIndex" json:"word"` // 敏感词
	Category    string    `gorm:"type:varchar(50);index" json:"category"`             // Deprecated: 旧分类字段，保留用于兼容
	CategoryID  uint      `gorm:"index" json:"category_id"`                           // 分类ID
	CategoryRel Category  `gorm:"foreignKey:CategoryID" json:"category_rel"`          // 分类关联
	Level       int       `gorm:"type:int;default:1" json:"level"`                    // 敏感级别：1-低，2-中，3-高
	IsActive    bool      `gorm:"default:true" json:"is_active"`                      // 是否启用
	Remark      string    `gorm:"type:varchar(500)" json:"remark"`                    // 备注
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName 指定表名
func (SensitiveWord) TableName() string {
	return "sensitive_words"
}

// SensitiveWordCategory 敏感词分类统计
type SensitiveWordCategory struct {
	Category string `json:"category"` // 分类标识 (Name)
	Label    string `json:"label"`    // 分类显示名称 (Label)
	Count    int    `json:"count"`
}
