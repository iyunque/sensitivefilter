package config

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

// Config 应用配置
type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Filter   FilterConfig   `mapstructure:"filter"`
	Log      LogConfig      `mapstructure:"log"`
	API      APIConfig      `mapstructure:"api"`
	Security SecurityConfig `mapstructure:"security"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port         int    `mapstructure:"port"`
	Mode         string `mapstructure:"mode"`
	ReadTimeout  int    `mapstructure:"read_timeout"`
	WriteTimeout int    `mapstructure:"write_timeout"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Type            string `mapstructure:"type"` // mysql
	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`
	Username        string `mapstructure:"username"`
	Password        string `mapstructure:"password"`
	Database        string `mapstructure:"database"`
	Charset         string `mapstructure:"charset"`
	ParseTime       bool   `mapstructure:"parse_time"`
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`
	MaxOpenConns    int    `mapstructure:"max_open_conns"`
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"`
}

// FilterConfig 过滤服务配置
type FilterConfig struct {
	SyncInterval string `mapstructure:"sync_interval"`
	AutoReload   bool   `mapstructure:"auto_reload"`
	ReplaceChar  string `mapstructure:"replace_char"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level      string `mapstructure:"level"`
	Format     string `mapstructure:"format"`
	Output     string `mapstructure:"output"`
	FilePath   string `mapstructure:"file_path"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxBackups int    `mapstructure:"max_backups"`
	MaxAge     int    `mapstructure:"max_age"`
}

// APIConfig API配置
type APIConfig struct {
	RateLimit     int  `mapstructure:"rate_limit"`
	EnableCORS    bool `mapstructure:"enable_cors"`
	EnableMetrics bool `mapstructure:"enable_metrics"`
	EnableSwagger bool `mapstructure:"enable_swagger"`
}

// SecurityConfig 安全配置
type SecurityConfig struct {
	EnableAuth  bool   `mapstructure:"enable_auth"`
	JWTSecret   string `mapstructure:"jwt_secret"`
	TokenExpire int    `mapstructure:"token_expire"`
}

// LoadConfig 加载配置
func LoadConfig(configPath string) (*Config, error) {
	var config Config

	// 设置viper配置
	viper.SetConfigType("yaml")

	// 如果提供了配置文件路径，使用该路径
	if configPath != "" {
		viper.SetConfigFile(configPath)
	} else {
		// 否则使用默认路径
		viper.SetConfigName("config")
		viper.AddConfigPath(".")
		viper.AddConfigPath("./config")
		viper.AddConfigPath("../config")
		viper.AddConfigPath("../../config")
	}

	// 读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// 绑定环境变量
	viper.AutomaticEnv()
	viper.SetEnvPrefix("SENSITIVE_FILTER")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// 将配置解析到结构体
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// 设置默认值
	setDefaults(&config)

	// 验证配置
	if err := validateConfig(&config); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	log.Printf("Config loaded from: %s", viper.ConfigFileUsed())
	return &config, nil
}

// setDefaults 设置默认值
func setDefaults(config *Config) {
	// 服务器配置默认值
	if config.Server.Port == 0 {
		config.Server.Port = 8080
	}
	if config.Server.Mode == "" {
		config.Server.Mode = "debug"
	}
	if config.Server.ReadTimeout == 0 {
		config.Server.ReadTimeout = 30
	}
	if config.Server.WriteTimeout == 0 {
		config.Server.WriteTimeout = 30
	}

	// 数据库配置默认值
	if config.Database.Type == "" {
		config.Database.Type = "mysql" // 默认使用MySQL
	}
	if config.Database.Host == "" {
		config.Database.Host = "localhost"
	}
	if config.Database.Port == 0 {
		config.Database.Port = 3306
	}
	if config.Database.Username == "" {
		config.Database.Username = "root"
	}
	if config.Database.Database == "" {
		config.Database.Database = "sensitive_filter"
	}
	if config.Database.Charset == "" {
		config.Database.Charset = "utf8mb4"
	}
	if config.Database.MaxIdleConns == 0 {
		config.Database.MaxIdleConns = 10
	}
	if config.Database.MaxOpenConns == 0 {
		config.Database.MaxOpenConns = 100
	}
	if config.Database.ConnMaxLifetime == 0 {
		config.Database.ConnMaxLifetime = 300
	}
	// 移除SQLite相关代码

	// 过滤服务配置默认值
	if config.Filter.SyncInterval == "" {
		config.Filter.SyncInterval = "0 */30 * * * *"
	}
	if config.Filter.ReplaceChar == "" {
		config.Filter.ReplaceChar = "*"
	}

	// 日志配置默认值
	if config.Log.Level == "" {
		config.Log.Level = "info"
	}
	if config.Log.Format == "" {
		config.Log.Format = "json"
	}
	if config.Log.Output == "" {
		config.Log.Output = "stdout"
	}
	if config.Log.FilePath == "" {
		config.Log.FilePath = "logs/sensitive-filter.log"
	}
	if config.Log.MaxSize == 0 {
		config.Log.MaxSize = 100
	}
	if config.Log.MaxBackups == 0 {
		config.Log.MaxBackups = 10
	}
	if config.Log.MaxAge == 0 {
		config.Log.MaxAge = 30
	}

	// API配置默认值
	if config.API.RateLimit == 0 {
		config.API.RateLimit = 100
	}

	// 安全配置默认值
	if config.Security.JWTSecret == "" {
		config.Security.JWTSecret = "your-jwt-secret-key-here"
	}
	if config.Security.TokenExpire == 0 {
		config.Security.TokenExpire = 24
	}
}

// validateConfig 验证配置
func validateConfig(config *Config) error {
	// 验证服务器配置
	if config.Server.Port < 1 || config.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", config.Server.Port)
	}
	if config.Server.Mode != "debug" && config.Server.Mode != "release" && config.Server.Mode != "test" {
		return fmt.Errorf("invalid server mode: %s", config.Server.Mode)
	}

	// 验证数据库配置
	if config.Database.Type != "mysql" && config.Database.Type != "sqlite" {
		return fmt.Errorf("invalid database type: %s, must be 'mysql' or 'sqlite'", config.Database.Type)
	}

	if config.Database.Type == "mysql" {
		if config.Database.Host == "" {
			return fmt.Errorf("database host is required for MySQL")
		}
		if config.Database.Username == "" {
			return fmt.Errorf("database username is required for MySQL")
		}
		if config.Database.Database == "" {
			return fmt.Errorf("database name is required for MySQL")
		}
	} else if config.Database.Type == "sqlite" {
		if config.Database.Database == "" {
			return fmt.Errorf("database file path is required for SQLite")
		}
	}

	// 验证过滤服务配置
	if config.Filter.SyncInterval == "" {
		return fmt.Errorf("filter sync interval is required")
	}

	// 验证日志配置
	if config.Log.Level != "debug" && config.Log.Level != "info" && config.Log.Level != "warn" && config.Log.Level != "error" {
		return fmt.Errorf("invalid log level: %s", config.Log.Level)
	}
	if config.Log.Format != "json" && config.Log.Format != "text" {
		return fmt.Errorf("invalid log format: %s", config.Log.Format)
	}
	if config.Log.Output != "stdout" && config.Log.Output != "file" {
		return fmt.Errorf("invalid log output: %s", config.Log.Output)
	}

	return nil
}

// GetDSN 获取数据库连接字符串
func (c *DatabaseConfig) GetDSN() string {
	if c.Type == "sqlite" {
		return c.Database
	}
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=%t&loc=Local",
		c.Username,
		c.Password,
		c.Host,
		c.Port,
		c.Database,
		c.Charset,
		c.ParseTime,
	)
}

// GetLogFilePath 获取日志文件路径
func (c *LogConfig) GetLogFilePath() string {
	if c.Output != "file" {
		return ""
	}

	// 确保日志目录存在
	logDir := filepath.Dir(c.FilePath)
	if err := os.MkdirAll(logDir, 0755); err != nil {
		log.Printf("Warning: failed to create log directory: %v", err)
		return ""
	}

	return c.FilePath
}

// IsDebugMode 检查是否为调试模式
func (c *ServerConfig) IsDebugMode() bool {
	return c.Mode == "debug"
}

// GetReplaceChar 获取替换字符
func (c *FilterConfig) GetReplaceChar() rune {
	if len(c.ReplaceChar) > 0 {
		return []rune(c.ReplaceChar)[0]
	}
	return '*'
}

// PrintConfig 打印配置信息（不包含敏感信息）
func (c *Config) PrintConfig() {
	log.Println("=== Configuration ===")
	log.Printf("Server: Port=%d, Mode=%s", c.Server.Port, c.Server.Mode)
	log.Printf("Database: Type=%s, Host=%s, Port=%d, Database=%s", c.Database.Type, c.Database.Host, c.Database.Port, c.Database.Database)
	log.Printf("Filter: SyncInterval=%s, AutoReload=%v", c.Filter.SyncInterval, c.Filter.AutoReload)
	log.Printf("Log: Level=%s, Format=%s, Output=%s", c.Log.Level, c.Log.Format, c.Log.Output)
	log.Printf("API: RateLimit=%d, EnableCORS=%v", c.API.RateLimit, c.API.EnableCORS)
	log.Printf("Security: EnableAuth=%v", c.Security.EnableAuth)
	log.Println("=====================")
}
