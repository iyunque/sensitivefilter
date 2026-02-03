package i18n

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// Message 消息结构
type Message struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Messages 消息集合
type Messages struct {
	Language string             `json:"language"`
	Messages map[string]Message `json:"messages"`
}

// I18n 国际化管理器
type I18n struct {
	mutex       sync.RWMutex
	languages   map[string]*Messages
	defaultLang string
}

var instance *I18n
var once sync.Once

// GetInstance 获取I18n单例实例
func GetInstance() *I18n {
	once.Do(func() {
		instance = &I18n{
			languages:   make(map[string]*Messages),
			defaultLang: "zh-CN",
		}
		instance.loadLanguages()
	})
	return instance
}

// loadLanguages 加载所有语言文件
func (i *I18n) loadLanguages() {
	// 定义支持的语言
	languages := []string{"zh-CN", "en-US"}

	for _, lang := range languages {
		messages := i.loadLanguageFile(lang)
		if messages != nil {
			i.languages[lang] = messages
		}
	}
}

// loadLanguageFile 加载单个语言文件
func (i *I18n) loadLanguageFile(language string) *Messages {
	// 尝试从多个路径加载
	paths := []string{
		filepath.Join("internal", "i18n", "locales", language+".json"),
		filepath.Join("locales", language+".json"),
		filepath.Join("i18n", "locales", language+".json"),
	}

	for _, path := range paths {
		if data, err := os.ReadFile(path); err == nil {
			var messages Messages
			if err := json.Unmarshal(data, &messages); err == nil {
				messages.Language = language
				return &messages
			}
		}
	}

	// 如果文件不存在，使用内置的默认消息
	return i.getBuiltinMessages(language)
}

// getBuiltinMessages 获取内置消息
func (i *I18n) getBuiltinMessages(language string) *Messages {
	switch language {
	case "zh-CN":
		return &Messages{
			Language: "zh-CN",
			Messages: zhCNMessages,
		}
	case "en-US":
		return &Messages{
			Language: "en-US",
			Messages: enUSMessages,
		}
	default:
		return &Messages{
			Language: "zh-CN",
			Messages: zhCNMessages,
		}
	}
}

// Translate 翻译消息
func (i *I18n) Translate(language, code string, params ...interface{}) string {
	i.mutex.RLock()
	defer i.mutex.RUnlock()

	// 获取指定语言的消息
	messages, ok := i.languages[language]
	if !ok {
		// 回退到默认语言
		messages = i.languages[i.defaultLang]
	}

	// 查找消息
	if msg, ok := messages.Messages[code]; ok {
		// 这里可以添加参数替换逻辑
		return msg.Message
	}

	// 如果找不到，返回代码本身
	return code
}

// GetSupportedLanguages 获取支持的语言列表
func (i *I18n) GetSupportedLanguages() []string {
	i.mutex.RLock()
	defer i.mutex.RUnlock()

	languages := make([]string, 0, len(i.languages))
	for lang := range i.languages {
		languages = append(languages, lang)
	}
	return languages
}

// SetDefaultLanguage 设置默认语言
func (i *I18n) SetDefaultLanguage(language string) {
	i.mutex.Lock()
	defer i.mutex.Unlock()

	if _, ok := i.languages[language]; ok {
		i.defaultLang = language
	}
}

// 内置中文消息
var zhCNMessages = map[string]Message{
	// 通用消息
	"success":         {"success", "操作成功"},
	"error":           {"error", "操作失败"},
	"invalid_request": {"invalid_request", "请求参数无效"},
	"unauthorized":    {"unauthorized", "未授权访问"},
	"forbidden":       {"forbidden", "权限不足"},
	"not_found":       {"not_found", "资源不存在"},
	"server_error":    {"server_error", "服务器内部错误"},

	// 认证相关
	"auth.invalid_credentials": {"auth.invalid_credentials", "用户名或密码错误"},
	"auth.token_expired":       {"auth.token_expired", "令牌已过期"},
	"auth.token_invalid":       {"auth.token_invalid", "令牌无效"},
	"auth.user_not_found":      {"auth.user_not_found", "用户不存在"},
	"auth.user_disabled":       {"auth.user_disabled", "用户已被禁用"},

	// 用户相关
	"user.create_success":    {"user.create_success", "用户创建成功"},
	"user.update_success":    {"user.update_success", "用户更新成功"},
	"user.delete_success":    {"user.delete_success", "用户删除成功"},
	"user.username_exists":   {"user.username_exists", "用户名已存在"},
	"user.email_exists":      {"user.email_exists", "邮箱已存在"},
	"user.password_mismatch": {"user.password_mismatch", "密码不匹配"},
	"user.invalid_role":      {"user.invalid_role", "无效的用户角色"},

	// 敏感词相关
	"sensitive_word.create_success": {"sensitive_word.create_success", "敏感词添加成功"},
	"sensitive_word.update_success": {"sensitive_word.update_success", "敏感词更新成功"},
	"sensitive_word.delete_success": {"sensitive_word.delete_success", "敏感词删除成功"},
	"sensitive_word.not_found":      {"sensitive_word.not_found", "敏感词不存在"},
	"sensitive_word.already_exists": {"sensitive_word.already_exists", "敏感词已存在"},

	// 文本检查相关
	"text_check.contains_sensitive": {"text_check.contains_sensitive", "文本包含敏感词"},
	"text_check.no_sensitive":       {"text_check.no_sensitive", "文本未包含敏感词"},

	// 系统状态相关
	"system.status.normal": {"system.status.normal", "正常"},
	"system.status.error":  {"system.status.error", "异常"},

	// 验证相关
	"validation.required":   {"validation.required", "{field}不能为空"},
	"validation.min_length": {"validation.min_length", "{field}长度不能少于{min}个字符"},
	"validation.max_length": {"validation.max_length", "{field}长度不能超过{max}个字符"},
	"validation.email":      {"validation.email", "请输入有效的邮箱地址"},
	"validation.username":   {"validation.username", "用户名只能包含字母、数字和下划线"},
}

// 内置英文消息
var enUSMessages = map[string]Message{
	// Common messages
	"success":         {"success", "Operation successful"},
	"error":           {"error", "Operation failed"},
	"invalid_request": {"invalid_request", "Invalid request parameters"},
	"unauthorized":    {"unauthorized", "Unauthorized access"},
	"forbidden":       {"forbidden", "Insufficient permissions"},
	"not_found":       {"not_found", "Resource not found"},
	"server_error":    {"server_error", "Internal server error"},

	// Authentication related
	"auth.invalid_credentials": {"auth.invalid_credentials", "Invalid username or password"},
	"auth.token_expired":       {"auth.token_expired", "Token expired"},
	"auth.token_invalid":       {"auth.token_invalid", "Invalid token"},
	"auth.user_not_found":      {"auth.user_not_found", "User not found"},
	"auth.user_disabled":       {"auth.user_disabled", "User is disabled"},

	// User related
	"user.create_success":    {"user.create_success", "User created successfully"},
	"user.update_success":    {"user.update_success", "User updated successfully"},
	"user.delete_success":    {"user.delete_success", "User deleted successfully"},
	"user.username_exists":   {"user.username_exists", "Username already exists"},
	"user.email_exists":      {"user.email_exists", "Email already exists"},
	"user.password_mismatch": {"user.password_mismatch", "Passwords do not match"},
	"user.invalid_role":      {"user.invalid_role", "Invalid user role"},

	// Sensitive word related
	"sensitive_word.create_success": {"sensitive_word.create_success", "Sensitive word added successfully"},
	"sensitive_word.update_success": {"sensitive_word.update_success", "Sensitive word updated successfully"},
	"sensitive_word.delete_success": {"sensitive_word.delete_success", "Sensitive word deleted successfully"},
	"sensitive_word.not_found":      {"sensitive_word.not_found", "Sensitive word not found"},
	"sensitive_word.already_exists": {"sensitive_word.already_exists", "Sensitive word already exists"},

	// Text check related
	"text_check.contains_sensitive": {"text_check.contains_sensitive", "Text contains sensitive words"},
	"text_check.no_sensitive":       {"text_check.no_sensitive", "Text does not contain sensitive words"},

	// System status related
	"system.status.normal": {"system.status.normal", "Normal"},
	"system.status.error":  {"system.status.error", "Error"},

	// Validation related
	"validation.required":   {"validation.required", "{field} is required"},
	"validation.min_length": {"validation.min_length", "{field} must be at least {min} characters"},
	"validation.max_length": {"validation.max_length", "{field} must not exceed {max} characters"},
	"validation.email":      {"validation.email", "Please enter a valid email address"},
	"validation.username":   {"validation.username", "Username can only contain letters, numbers and underscores"},
}
