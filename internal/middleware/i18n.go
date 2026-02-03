package middleware

import (
	"net/http"
	"strings"

	"sensitivefilter/internal/i18n"

	"github.com/gin-gonic/gin"
)

// LanguageMiddleware 语言中间件
func LanguageMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取语言偏好，优先级：
		// 1. 查询参数 lang
		// 2. Accept-Language 头
		// 3. 默认语言 (zh-CN)
		language := getLanguageFromRequest(c)

		// 将语言设置到上下文中
		c.Set("language", language)

		// 设置响应头
		c.Header("Content-Language", language)

		c.Next()
	}
}

// getLanguageFromRequest 从请求中获取语言
func getLanguageFromRequest(c *gin.Context) string {
	// 1. 检查查询参数
	if lang := c.Query("lang"); lang != "" {
		return normalizeLanguage(lang)
	}

	// 2. 检查Accept-Language头
	acceptLang := c.GetHeader("Accept-Language")
	if acceptLang != "" {
		// 解析Accept-Language头，获取第一个支持的语言
		languages := parseAcceptLanguage(acceptLang)
		for _, lang := range languages {
			normalized := normalizeLanguage(lang)
			if isSupportedLanguage(normalized) {
				return normalized
			}
		}
	}

	// 3. 返回默认语言
	return "zh-CN"
}

// normalizeLanguage 规范化语言代码
func normalizeLanguage(lang string) string {
	lang = strings.ToLower(lang)

	// 处理常见的语言代码变体
	switch {
	case strings.HasPrefix(lang, "zh"):
		// 中文变体：zh-cn, zh-tw, zh-hk, zh-sg 等
		if strings.Contains(lang, "cn") {
			return "zh-CN"
		}
		if strings.Contains(lang, "tw") || strings.Contains(lang, "hk") {
			return "zh-TW" // 暂时不支持繁体，回退到简体
		}
		return "zh-CN"
	case strings.HasPrefix(lang, "en"):
		// 英文变体：en-us, en-gb, en-au, en-ca 等
		return "en-US"
	default:
		// 其他语言，检查是否支持
		if isSupportedLanguage(lang) {
			return strings.ToUpper(lang[:2]) + "-" + strings.ToUpper(lang[2:])
		}
		return "zh-CN"
	}
}

// parseAcceptLanguage 解析Accept-Language头
func parseAcceptLanguage(header string) []string {
	// Accept-Language格式：en-US,en;q=0.9,zh-CN;q=0.8,zh;q=0.7
	var languages []string

	parts := strings.Split(header, ",")
	for _, part := range parts {
		// 移除质量参数
		lang := strings.Split(strings.TrimSpace(part), ";")[0]
		if lang != "" {
			languages = append(languages, lang)
		}
	}

	return languages
}

// isSupportedLanguage 检查是否支持该语言
func isSupportedLanguage(lang string) bool {
	supported := i18n.GetInstance().GetSupportedLanguages()
	for _, supportedLang := range supported {
		if strings.EqualFold(lang, supportedLang) {
			return true
		}
	}
	return false
}

// GetLanguageFromContext 从上下文中获取语言
func GetLanguageFromContext(c *gin.Context) string {
	if lang, exists := c.Get("language"); exists {
		return lang.(string)
	}
	return "zh-CN"
}

// T 翻译消息（简化版）
func T(c *gin.Context, code string, params ...interface{}) string {
	language := GetLanguageFromContext(c)
	return i18n.GetInstance().Translate(language, code, params...)
}

// SuccessResponse 成功响应
func SuccessResponse(c *gin.Context, data interface{}) {
	language := GetLanguageFromContext(c)
	message := i18n.GetInstance().Translate(language, "success")

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": message,
		"data":    data,
	})
}

// ErrorResponse 错误响应
func ErrorResponse(c *gin.Context, statusCode int, code string, data interface{}) {
	language := GetLanguageFromContext(c)
	message := i18n.GetInstance().Translate(language, code)

	c.JSON(statusCode, gin.H{
		"success": false,
		"message": message,
		"code":    code,
		"data":    data,
	})
}

// ValidationErrorResponse 验证错误响应
func ValidationErrorResponse(c *gin.Context, errors map[string]string) {
	language := GetLanguageFromContext(c)
	message := i18n.GetInstance().Translate(language, "invalid_request")

	c.JSON(http.StatusBadRequest, gin.H{
		"success": false,
		"message": message,
		"code":    "invalid_request",
		"errors":  errors,
	})
}
