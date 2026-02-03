package service

import (
	"fmt"
	"log"
	"sync"
	"time"

	"sensitivefilter/internal/models"
	"sensitivefilter/pkg/trie"

	"github.com/robfig/cron/v3"
)

// FilterService 敏感词过滤服务
type FilterService struct {
	trie          *trie.SensitiveWordTrie
	db            *Database
	mu            sync.RWMutex
	lastSyncTime  time.Time
	cronScheduler *cron.Cron
	config        *Config
}

// Config 服务配置
type Config struct {
	SyncInterval string `yaml:"sync_interval"` // 同步间隔，cron表达式
	AutoReload   bool   `yaml:"auto_reload"`   // 是否自动重新加载
}

// NewFilterService 创建新的过滤服务
func NewFilterService(db *Database, config *Config) (*FilterService, error) {
	service := &FilterService{
		trie:         trie.NewSensitiveWordTrie(),
		db:           db,
		mu:           sync.RWMutex{},
		lastSyncTime: time.Time{},
		config:       config,
	}

	// 初始加载敏感词
	if err := service.loadSensitiveWords(); err != nil {
		return nil, fmt.Errorf("failed to load sensitive words: %w", err)
	}

	// 启动定时同步
	if config.AutoReload && config.SyncInterval != "" {
		if err := service.startCronSync(); err != nil {
			log.Printf("Warning: failed to start cron sync: %v", err)
		}
	}

	return service, nil
}

// loadSensitiveWords 从数据库加载敏感词到内存
func (s *FilterService) loadSensitiveWords() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 清空当前Trie树
	s.trie.Clear()

	// 从数据库获取所有活跃的敏感词
	words, err := s.db.GetAllSensitiveWords()
	if err != nil {
		return fmt.Errorf("failed to get sensitive words from database: %w", err)
	}

	// 添加到Trie树
	for _, word := range words {
		category := word.Category
		categoryLabel := word.Category // Default to category name
		if word.CategoryRel.ID != 0 {
			category = word.CategoryRel.Name
			categoryLabel = word.CategoryRel.Label
		}
		s.trie.AddWord(word.Word, category, categoryLabel, word.Level)
	}

	s.lastSyncTime = time.Now()
	log.Printf("Loaded %d sensitive words into memory at %s", len(words), s.lastSyncTime.Format("2006-01-02 15:04:05"))

	// 统计分类信息
	categories := s.trie.GetCategories()
	for category, count := range categories {
		log.Printf("Category '%s': %d words", category, count)
	}

	return nil
}

// startCronSync 启动定时同步
func (s *FilterService) startCronSync() error {
	s.cronScheduler = cron.New()

	// 添加定时任务
	_, err := s.cronScheduler.AddFunc(s.config.SyncInterval, func() {
		log.Printf("Starting scheduled sync at %s", time.Now().Format("2006-01-02 15:04:05"))
		if err := s.loadSensitiveWords(); err != nil {
			log.Printf("Failed to sync sensitive words: %v", err)
		}
	})
	if err != nil {
		return fmt.Errorf("failed to add cron job: %w", err)
	}

	// 启动定时器
	s.cronScheduler.Start()
	log.Printf("Cron sync started with schedule: %s", s.config.SyncInterval)
	return nil
}

// Stop 停止服务
func (s *FilterService) Stop() {
	if s.cronScheduler != nil {
		s.cronScheduler.Stop()
		log.Println("Cron scheduler stopped")
	}
}

// CheckText 检查文本是否包含敏感词
func (s *FilterService) CheckText(text string) (bool, []trie.MatchResult, time.Duration) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	start := time.Now()
	contains, matches := s.trie.Check(text)
	elapsed := time.Since(start)
	return contains, matches, elapsed
}

// FilterText 过滤文本中的敏感词
func (s *FilterService) FilterText(text string) (string, bool, []trie.MatchResult, time.Duration) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	start := time.Now()
	filteredText, contains, matches := s.trie.FilterText(text)
	elapsed := time.Since(start)
	return filteredText, contains, matches, elapsed
}

// ReplaceText 替换文本中的敏感词
func (s *FilterService) ReplaceText(text string, replaceChar rune) (string, []trie.MatchResult, time.Duration) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	start := time.Now()
	filteredText, matches := s.trie.Replace(text, replaceChar)
	elapsed := time.Since(start)
	return filteredText, matches, elapsed
}

// IsSensitive 快速检查是否包含敏感词
func (s *FilterService) IsSensitive(text string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.trie.IsSensitive(text)
}

// GetMatchResults 获取匹配结果
func (s *FilterService) GetMatchResults(text string) []trie.MatchResult {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.trie.FindAll(text)
}

// SyncNow 立即同步敏感词
func (s *FilterService) SyncNow() error {
	log.Println("Manual sync triggered")
	return s.loadSensitiveWords()
}

// GetStats 获取统计信息
func (s *FilterService) GetStats() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	wordCount := s.trie.GetWordCount()
	categories := s.trie.GetCategories()

	// 获取数据库统计
	dbWordCount, _ := s.db.GetWordCount()
	dbActiveCount, _ := s.db.GetActiveWordCount()
	dbInactiveCount, _ := s.db.GetInactiveWordCount()

	return map[string]interface{}{
		"memory_word_count":       wordCount,
		"memory_categories":       categories,
		"database_total_words":    dbWordCount,
		"database_active_words":   dbActiveCount,
		"database_inactive_words": dbInactiveCount,
		"last_sync_time":          s.lastSyncTime.Format("2006-01-02 15:04:05"),
		"sync_interval":           s.config.SyncInterval,
		"auto_reload":             s.config.AutoReload,
	}
}

// AddWord 添加敏感词到数据库和内存
func (s *FilterService) AddWord(word string, categoryID uint, categoryName string, level int, remark string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 确定分类ID和名称
	var finalCategoryID uint = categoryID
	var finalCategoryName string = categoryName
	var finalCategoryLabel string = categoryName // 默认为名称

	if finalCategoryID == 0 && finalCategoryName != "" {
		// 查找分类
		var cat models.Category
		if err := s.db.DB.Where("name = ?", finalCategoryName).First(&cat).Error; err == nil {
			finalCategoryID = cat.ID
			finalCategoryLabel = cat.Label
		} else {
			// 如果不存在，是否自动创建？
			// 既然有了分类管理，最好不要自动创建，而是报错或者作为"未分类"
			// 但为了兼容旧API，我们可以自动创建
			newCat := models.Category{Name: finalCategoryName, Label: finalCategoryName}
			if err := s.db.DB.Create(&newCat).Error; err == nil {
				finalCategoryID = newCat.ID
				finalCategoryLabel = newCat.Label
			}
		}
	} else if finalCategoryID > 0 {
		var cat models.Category
		if err := s.db.DB.First(&cat, finalCategoryID).Error; err == nil {
			finalCategoryName = cat.Name
			finalCategoryLabel = cat.Label
		}
	}

	// 添加到数据库
	sensitiveWord := models.SensitiveWord{
		Word:       word,
		Category:   finalCategoryName, // 兼容旧字段
		CategoryID: finalCategoryID,
		Level:      level,
		IsActive:   true,
		Remark:     remark,
	}

	if err := s.db.AddSensitiveWord(sensitiveWord); err != nil {
		return fmt.Errorf("failed to add word to database: %w", err)
	}

	// 添加到内存
	s.trie.AddWord(word, finalCategoryName, finalCategoryLabel, level)
	return nil
}

// RemoveWord 从数据库和内存中移除敏感词
func (s *FilterService) RemoveWord(id uint) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 从数据库获取单词信息
	word, err := s.db.GetSensitiveWordByID(id)
	if err != nil {
		return fmt.Errorf("failed to get word from database: %w", err)
	}

	// 从数据库软删除
	if err := s.db.SoftDeleteSensitiveWord(id); err != nil {
		return fmt.Errorf("failed to soft delete word from database: %w", err)
	}

	// 从内存中移除
	s.trie.RemoveWord(word.Word)
	return nil
}

// UpdateWord 更新敏感词
func (s *FilterService) UpdateWord(id uint, word string, categoryID uint, categoryName string, level int, remark string, isActive bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 获取旧的单词信息
	oldWord, err := s.db.GetSensitiveWordByID(id)
	if err != nil {
		return fmt.Errorf("failed to get old word from database: %w", err)
	}

	// 确定分类ID和名称
	var finalCategoryID uint = categoryID
	var finalCategoryName string = categoryName
	var finalCategoryLabel string = categoryName

	// 逻辑同 AddWord
	if finalCategoryID == 0 && finalCategoryName != "" {
		var cat models.Category
		if err := s.db.DB.Where("name = ?", finalCategoryName).First(&cat).Error; err == nil {
			finalCategoryID = cat.ID
			finalCategoryLabel = cat.Label
		} else {
			newCat := models.Category{Name: finalCategoryName, Label: finalCategoryName}
			if err := s.db.DB.Create(&newCat).Error; err == nil {
				finalCategoryID = newCat.ID
				finalCategoryLabel = newCat.Label
			}
		}
	} else if finalCategoryID > 0 {
		var cat models.Category
		if err := s.db.DB.First(&cat, finalCategoryID).Error; err == nil {
			finalCategoryName = cat.Name
			finalCategoryLabel = cat.Label
		}
	}

	// 更新数据库
	updatedWord := models.SensitiveWord{
		Word:       word,
		Category:   finalCategoryName,
		CategoryID: finalCategoryID,
		Level:      level,
		IsActive:   isActive,
		Remark:     remark,
	}

	if err := s.db.UpdateSensitiveWord(id, updatedWord); err != nil {
		return fmt.Errorf("failed to update word in database: %w", err)
	}

	// 更新内存
	// 先移除旧的
	s.trie.RemoveWord(oldWord.Word)
	// 如果仍然活跃，添加新的
	if isActive {
		s.trie.AddWord(word, finalCategoryName, finalCategoryLabel, level)
	}

	return nil
}

// SearchWords 搜索敏感词
func (s *FilterService) SearchWords(keyword, category string, page, pageSize int) ([]models.SensitiveWord, int64, error) {
	return s.db.SearchSensitiveWords(keyword, category, page, pageSize)
}

// GetCategories 获取所有分类
func (s *FilterService) GetCategories() ([]models.SensitiveWordCategory, error) {
	return s.db.GetCategories()
}

// GetWordCount 获取单词数量
func (s *FilterService) GetWordCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.trie.GetWordCount()
}

// GetAllWords 获取所有敏感词
func (s *FilterService) GetAllWords() []struct {
	Word          string
	Category      string
	CategoryLabel string
	Level         int
} {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.trie.GetAllWords()
}

// HealthCheck 健康检查
func (s *FilterService) HealthCheck() error {
	// 检查数据库连接
	if err := s.db.HealthCheck(); err != nil {
		return fmt.Errorf("database health check failed: %w", err)
	}

	// 检查内存中的单词数量
	wordCount := s.GetWordCount()
	if wordCount == 0 {
		return fmt.Errorf("no words loaded in memory")
	}

	return nil
}

// OptimizeMemory 优化内存使用
func (s *FilterService) OptimizeMemory() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.trie.Optimize()
	log.Println("Memory optimization completed")
}

// ExportWords 导出敏感词
func (s *FilterService) ExportWords() map[string]struct {
	Category      string
	CategoryLabel string
	Level         int
} {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.trie.ToMap()
}

// ImportWords 导入敏感词
func (s *FilterService) ImportWords(wordMap map[string]struct {
	Category      string
	CategoryLabel string
	Level         int
}) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 清空当前Trie树
	s.trie.Clear()

	// 加载新的单词
	s.trie.LoadFromMap(wordMap)

	// 同步到数据库（可选）
	// 这里可以添加将导入的单词保存到数据库的逻辑

	s.lastSyncTime = time.Now()
	log.Printf("Imported %d words from map", len(wordMap))
	return nil
}

// BatchAddWords 批量添加敏感词
func (s *FilterService) BatchAddWords(words []string, categoryID uint, categoryName string, level int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 确定分类ID和名称
	var finalCategoryID uint = categoryID
	var finalCategoryName string = categoryName
	var finalCategoryLabel string = categoryName

	if finalCategoryID == 0 && finalCategoryName != "" {
		var cat models.Category
		if err := s.db.DB.Where("name = ?", finalCategoryName).First(&cat).Error; err == nil {
			finalCategoryID = cat.ID
			finalCategoryLabel = cat.Label
		} else {
			newCat := models.Category{Name: finalCategoryName, Label: finalCategoryName}
			if err := s.db.DB.Create(&newCat).Error; err == nil {
				finalCategoryID = newCat.ID
				finalCategoryLabel = newCat.Label
			}
		}
	} else if finalCategoryID > 0 {
		var cat models.Category
		if err := s.db.DB.First(&cat, finalCategoryID).Error; err == nil {
			finalCategoryName = cat.Name
			finalCategoryLabel = cat.Label
		}
	}

	// 添加到内存
	s.trie.BatchAddWords(words, finalCategoryName, finalCategoryLabel, level)

	// 准备数据库记录
	var dbWords []models.SensitiveWord
	for _, word := range words {
		dbWords = append(dbWords, models.SensitiveWord{
			Word:       word,
			Category:   finalCategoryName,
			CategoryID: finalCategoryID,
			Level:      level,
			IsActive:   true,
		})
	}

	// 添加到数据库
	return s.db.BatchAddSensitiveWords(dbWords)
}

// GetLastSyncTime 获取最后同步时间
func (s *FilterService) GetLastSyncTime() time.Time {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastSyncTime
}

// SetSyncInterval 设置同步间隔
func (s *FilterService) SetSyncInterval(interval string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 停止旧的定时器
	if s.cronScheduler != nil {
		s.cronScheduler.Stop()
	}

	// 更新配置
	s.config.SyncInterval = interval

	// 启动新的定时器
	if s.config.AutoReload && interval != "" {
		s.cronScheduler = cron.New()
		_, err := s.cronScheduler.AddFunc(interval, func() {
			log.Printf("Starting scheduled sync at %s", time.Now().Format("2006-01-02 15:04:05"))
			if err := s.loadSensitiveWords(); err != nil {
				log.Printf("Failed to sync sensitive words: %v", err)
			}
		})
		if err != nil {
			return fmt.Errorf("failed to add cron job: %w", err)
		}
		s.cronScheduler.Start()
	}

	log.Printf("Sync interval updated to: %s", interval)
	return nil
}
