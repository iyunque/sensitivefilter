package service

import "sensitivefilter/pkg/trie"

// MatchResult 匹配结果类型别名
type MatchResult = trie.MatchResult

// SensitiveWord 敏感词类型别名
type SensitiveWord struct {
	ID         uint   `json:"id"`
	Word       string `json:"word"`
	Category   string `json:"category"`
	Level      int    `json:"level"`
	IsActive   bool   `json:"is_active"`
	Remark     string `json:"remark"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}