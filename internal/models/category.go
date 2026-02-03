package models

import "time"

// Category 敏感词分类模型
type Category struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Name      string    `gorm:"type:varchar(50);not null;uniqueIndex" json:"name"` // 分类名称
	Label     string    `gorm:"type:varchar(50);not null" json:"label"`            // 显示名称（中文）
	SortOrder int       `gorm:"type:int;default:0" json:"sort_order"`              // 排序
	Remark    string    `gorm:"type:varchar(500)" json:"remark"`                   // 备注
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 指定表名
func (Category) TableName() string {
	return "categories"
}
