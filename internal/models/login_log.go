package models

import (
	"time"
)

// LoginLog 用户登录日志模型
type LoginLog struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index;not null" json:"user_id"`
	Username  string    `gorm:"size:50;not null" json:"username"`
	IPAddress string    `gorm:"size:45" json:"ip_address"` // IPv6最大长度45
	UserAgent string    `gorm:"type:text" json:"user_agent,omitempty"`
	Status    string    `gorm:"size:20;not null" json:"status"`   // success, failed
	Reason    string    `gorm:"size:255" json:"reason,omitempty"` // 失败原因
	LoginAt   time.Time `gorm:"index;not null" json:"login_at"`
	CreatedAt time.Time `json:"created_at"`
}

// LoginLogResponse 登录日志响应
type LoginLogResponse struct {
	ID        uint      `json:"id"`
	UserID    uint      `json:"user_id"`
	Username  string    `json:"username"`
	IPAddress string    `json:"ip_address"`
	UserAgent string    `json:"user_agent,omitempty"`
	Status    string    `json:"status"`
	Reason    string    `json:"reason,omitempty"`
	LoginAt   time.Time `json:"login_at"`
	CreatedAt time.Time `json:"created_at"`
}

// ToResponse 转换为响应格式
func (l *LoginLog) ToResponse() LoginLogResponse {
	return LoginLogResponse{
		ID:        l.ID,
		UserID:    l.UserID,
		Username:  l.Username,
		IPAddress: l.IPAddress,
		UserAgent: l.UserAgent,
		Status:    l.Status,
		Reason:    l.Reason,
		LoginAt:   l.LoginAt,
		CreatedAt: l.CreatedAt,
	}
}

// LoginLogRequest 登录日志查询请求
type LoginLogRequest struct {
	UserID   uint   `json:"user_id,omitempty"`
	Username string `json:"username,omitempty"`
	Status   string `json:"status,omitempty"`
	StartAt  string `json:"start_at,omitempty"` // 格式: 2006-01-02
	EndAt    string `json:"end_at,omitempty"`   // 格式: 2006-01-02
	Page     int    `json:"page" binding:"min=1"`
	PageSize int    `json:"page_size" binding:"min=1,max=100"`
}

// LoginLogStats 登录日志统计
type LoginLogStats struct {
	TotalLogins     int64 `json:"total_logins"`
	SuccessLogins   int64 `json:"success_logins"`
	FailedLogins    int64 `json:"failed_logins"`
	TodayLogins     int64 `json:"today_logins"`
	YesterdayLogins int64 `json:"yesterday_logins"`
	WeekLogins      int64 `json:"week_logins"`
	MonthLogins     int64 `json:"month_logins"`
}
