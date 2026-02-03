package service

import (
	"fmt"
	"log"
	"time"

	"sensitivefilter/config"
	"sensitivefilter/internal/models"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Database 数据库服务
type Database struct {
	DB *gorm.DB
}

// NewDatabase 创建数据库连接
func NewDatabase(dbConfig *config.DatabaseConfig) (*Database, error) {
	// 配置GORM日志
	newLogger := logger.New(
		log.New(log.Writer(), "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
			ParameterizedQueries:      true,
			Colorful:                  true,
		},
	)

	// 选择数据库驱动
	var dialector gorm.Dialector
	if dbConfig.Type == "sqlite" {
		dialector = sqlite.Open(dbConfig.GetDSN())
	} else {
		dialector = mysql.Open(dbConfig.GetDSN())
	}

	// 连接数据库
	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: newLogger,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %w", err)
	}

	if dbConfig.Type == "sqlite" {
		log.Printf("Connected to SQLite database: %s", dbConfig.Database)
	} else {
		log.Printf("Connected to MySQL database: %s:%d/%s", dbConfig.Host, dbConfig.Port, dbConfig.Database)
	}

	// 自动迁移表结构
	err = db.AutoMigrate(&models.SensitiveWord{}, &models.User{}, &models.Category{})
	if err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	// 迁移旧数据
	if err := migrateCategories(db); err != nil {
		log.Printf("Warning: failed to migrate categories: %v", err)
	}

	return &Database{DB: db}, nil
}

// migrateCategories 迁移旧的分类数据
func migrateCategories(db *gorm.DB) error {
	var count int64
	if err := db.Model(&models.Category{}).Count(&count).Error; err != nil {
		return err
	}

	// 如果分类表为空，尝试从 sensitive_words 表迁移
	if count == 0 {
		var categories []string
		// 获取所有不重复的分类
		if err := db.Model(&models.SensitiveWord{}).
			Distinct("category").
			Pluck("category", &categories).Error; err != nil {
			return err
		}

		for _, catName := range categories {
			if catName == "" {
				continue
			}
			
			// 创建分类
			category := models.Category{
				Name:  catName,
				Label: catName, // 默认显示名称同名
			}
			if err := db.Create(&category).Error; err != nil {
				return err
			}

			// 更新关联的敏感词
			if err := db.Model(&models.SensitiveWord{}).
				Where("category = ?", catName).
				Update("category_id", category.ID).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

// Close 关闭数据库连接
func (d *Database) Close() error {
	sqlDB, err := d.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// GetAllSensitiveWords 获取所有敏感词
func (d *Database) GetAllSensitiveWords() ([]models.SensitiveWord, error) {
	var words []models.SensitiveWord
	result := d.DB.Preload("CategoryRel").Where("is_active = ?", true).Find(&words)
	if result.Error != nil {
		return nil, result.Error
	}
	return words, nil
}

// GetSensitiveWordsByCategory 根据分类获取敏感词
func (d *Database) GetSensitiveWordsByCategory(category string) ([]models.SensitiveWord, error) {
	var words []models.SensitiveWord
	// 联表查询
	result := d.DB.Preload("CategoryRel").
		Joins("JOIN categories ON sensitive_words.category_id = categories.id").
		Where("categories.name = ? AND sensitive_words.is_active = ?", category, true).
		Find(&words)

	if result.Error != nil {
		return nil, result.Error
	}
	return words, nil
}

// AddSensitiveWord 添加敏感词
func (d *Database) AddSensitiveWord(word models.SensitiveWord) error {
	result := d.DB.Create(&word)
	return result.Error
}

// BatchAddSensitiveWords 批量添加敏感词
func (d *Database) BatchAddSensitiveWords(words []models.SensitiveWord) error {
	if len(words) == 0 {
		return nil
	}

	// 使用事务批量插入
	return d.DB.Transaction(func(tx *gorm.DB) error {
		for _, word := range words {
			if err := tx.Create(&word).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// UpdateSensitiveWord 更新敏感词
func (d *Database) UpdateSensitiveWord(id uint, word models.SensitiveWord) error {
	result := d.DB.Model(&models.SensitiveWord{}).Where("id = ?", id).Updates(word)
	return result.Error
}

// DeleteSensitiveWord 删除敏感词
func (d *Database) DeleteSensitiveWord(id uint) error {
	result := d.DB.Delete(&models.SensitiveWord{}, id)
	return result.Error
}

// SoftDeleteSensitiveWord 软删除敏感词（标记为不活跃）
func (d *Database) SoftDeleteSensitiveWord(id uint) error {
	result := d.DB.Model(&models.SensitiveWord{}).Where("id = ?", id).Update("is_active", false)
	return result.Error
}

// GetSensitiveWordByID 根据ID获取敏感词
func (d *Database) GetSensitiveWordByID(id uint) (*models.SensitiveWord, error) {
	var word models.SensitiveWord
	result := d.DB.First(&word, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &word, nil
}

// SearchSensitiveWords 搜索敏感词
func (d *Database) SearchSensitiveWords(keyword string, category string, page, pageSize int) ([]models.SensitiveWord, int64, error) {
	var words []models.SensitiveWord
	var total int64

	query := d.DB.Model(&models.SensitiveWord{}).
		Preload("CategoryRel").
		Joins("LEFT JOIN categories ON sensitive_words.category_id = categories.id").
		Where("sensitive_words.is_active = ?", true)

	if keyword != "" {
		query = query.Where("sensitive_words.word LIKE ?", "%"+keyword+"%")
	}

	if category != "" {
		// 支持按分类ID或分类名称搜索
		query = query.Where("categories.name = ? OR sensitive_words.category_id = ?", category, category)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	result := query.Offset(offset).Limit(pageSize).Find(&words)
	if result.Error != nil {
		return nil, 0, result.Error
	}

	return words, total, nil
}

// GetCategories 获取所有分类
func (d *Database) GetCategories() ([]models.SensitiveWordCategory, error) {
	var categories []models.SensitiveWordCategory

	// 使用新的分类表进行统计
	result := d.DB.Model(&models.SensitiveWord{}).
		Select("categories.name as category, categories.label as label, COUNT(*) as count").
		Joins("LEFT JOIN categories ON sensitive_words.category_id = categories.id").
		Where("sensitive_words.is_active = ?", true).
		Group("categories.name, categories.label").
		Find(&categories)

	if result.Error != nil {
		return nil, result.Error
	}

	return categories, nil
}

// GetWordCount 获取敏感词总数
func (d *Database) GetWordCount() (int64, error) {
	var count int64
	result := d.DB.Model(&models.SensitiveWord{}).Where("is_active = ?", true).Count(&count)
	return count, result.Error
}

// GetActiveWordCount 获取活跃敏感词数量
func (d *Database) GetActiveWordCount() (int64, error) {
	var count int64
	result := d.DB.Model(&models.SensitiveWord{}).Where("is_active = ?", true).Count(&count)
	return count, result.Error
}

// GetInactiveWordCount 获取不活跃敏感词数量
func (d *Database) GetInactiveWordCount() (int64, error) {
	var count int64
	result := d.DB.Model(&models.SensitiveWord{}).Where("is_active = ?", false).Count(&count)
	return count, result.Error
}

// Category Operations

// GetAllCategories 获取所有分类
func (d *Database) GetAllCategories() ([]models.Category, error) {
	var categories []models.Category
	result := d.DB.Order("sort_order desc, id asc").Find(&categories)
	return categories, result.Error
}

// CreateCategory 创建分类
func (d *Database) CreateCategory(category *models.Category) error {
	return d.DB.Create(category).Error
}

// UpdateCategory 更新分类
func (d *Database) UpdateCategory(id uint, category *models.Category) error {
	return d.DB.Model(&models.Category{}).Where("id = ?", id).Updates(category).Error
}

// DeleteCategory 删除分类
func (d *Database) DeleteCategory(id uint) error {
	return d.DB.Delete(&models.Category{}, id).Error
}

// GetCategoryByID 根据ID获取分类
func (d *Database) GetCategoryByID(id uint) (*models.Category, error) {
	var category models.Category
	if err := d.DB.First(&category, id).Error; err != nil {
		return nil, err
	}
	return &category, nil
}

// GetWordsUpdatedAfter 获取指定时间后更新的敏感词
func (d *Database) GetWordsUpdatedAfter(t time.Time) ([]models.SensitiveWord, error) {
	var words []models.SensitiveWord
	result := d.DB.Where("updated_at > ?", t).Find(&words)
	if result.Error != nil {
		return nil, result.Error
	}
	return words, nil
}

// GetWordsByLevel 根据敏感级别获取敏感词
func (d *Database) GetWordsByLevel(level int) ([]models.SensitiveWord, error) {
	var words []models.SensitiveWord
	result := d.DB.Where("level = ? AND is_active = ?", level, true).Find(&words)
	if result.Error != nil {
		return nil, result.Error
	}
	return words, nil
}

// CleanInactiveWords 清理不活跃的敏感词
func (d *Database) CleanInactiveWords() (int64, error) {
	result := d.DB.Where("is_active = ?", false).Delete(&models.SensitiveWord{})
	return result.RowsAffected, result.Error
}

// HealthCheck 数据库健康检查
func (d *Database) HealthCheck() error {
	sqlDB, err := d.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Ping()
}

// CreateTestData 创建测试数据
func (d *Database) CreateTestData() error {
	testWords := []models.SensitiveWord{
		{Word: "习近平", Category: "政治", Level: 3, IsActive: true, Remark: "国家领导人"},
		{Word: "共产党", Category: "政治", Level: 3, IsActive: true, Remark: "政党名称"},
		{Word: "色情", Category: "色情", Level: 3, IsActive: true, Remark: "色情内容"},
		{Word: "赌博", Category: "违法", Level: 3, IsActive: true, Remark: "赌博行为"},
		{Word: "毒品", Category: "违法", Level: 3, IsActive: true, Remark: "毒品相关"},
		{Word: "诈骗", Category: "违法", Level: 2, IsActive: true, Remark: "诈骗行为"},
		{Word: "暴力", Category: "暴力", Level: 2, IsActive: true, Remark: "暴力内容"},
		{Word: "恐怖", Category: "暴力", Level: 3, IsActive: true, Remark: "恐怖内容"},
		{Word: "广告", Category: "广告", Level: 1, IsActive: true, Remark: "广告内容"},
		{Word: "垃圾", Category: "广告", Level: 1, IsActive: true, Remark: "垃圾信息"},
	}

	return d.BatchAddSensitiveWords(testWords)
}
