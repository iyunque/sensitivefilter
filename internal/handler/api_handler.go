package handler

import (
	"fmt"
	"net/http"
	"runtime"
	"strconv"
	"time"

	"sensitivefilter/internal/middleware"
	"sensitivefilter/internal/models"
	"sensitivefilter/internal/service"
	"sensitivefilter/pkg/trie"

	"github.com/gin-gonic/gin"
)

// APIHandler API处理器
type APIHandler struct {
	filterService       *service.FilterService
	totalAPICallCount   int64 // 总API调用次数
	sensitiveFoundCount int64 // 发现敏感词的API调用次数
}

// NewAPIHandler 创建新的API处理器
func NewAPIHandler(filterService *service.FilterService) *APIHandler {
	return &APIHandler{
		filterService:       filterService,
		totalAPICallCount:   0,
		sensitiveFoundCount: 0,
	}
}

// incrementTotalAPICall 增加总API调用计数
func (h *APIHandler) incrementTotalAPICall() {
	h.totalAPICallCount++
}

// incrementSensitiveFoundCount 增加发现敏感词的API调用计数
func (h *APIHandler) incrementSensitiveFoundCount() {
	h.sensitiveFoundCount++
}

// getTotalAPICallCount 获取总API调用计数
func (h *APIHandler) getTotalAPICallCount() int64 {
	return h.totalAPICallCount
}

// getSensitiveFoundCount 获取发现敏感词的API调用计数
func (h *APIHandler) getSensitiveFoundCount() int64 {
	return h.sensitiveFoundCount
}

// formatProcessingTime 格式化处理时间为毫秒数
func (h *APIHandler) formatProcessingTime(elapsed time.Duration) string {
	// 将时间转换为毫秒，保留3位小数
	ms := float64(elapsed.Nanoseconds()) / 1_000_000.0
	return fmt.Sprintf("%.3fms", ms)
}

// CheckRequest 检查请求
type CheckRequest struct {
	Text string `json:"text" binding:"required"`
}

// CheckResponse 检查响应
type CheckResponse struct {
	ContainsSensitive bool                   `json:"contains_sensitive"`
	Matches           []trie.MatchResult     `json:"matches,omitempty"`
	FilteredText      string                 `json:"filtered_text,omitempty"`
	Stats             map[string]interface{} `json:"stats,omitempty"`
	ProcessingTime    string                 `json:"processing_time,omitempty"`
}

// FilterRequest 过滤请求
type FilterRequest struct {
	Text        string `json:"text" binding:"required"`
	ReplaceChar string `json:"replace_char,omitempty"`
}

// FilterResponse 过滤响应
type FilterResponse struct {
	OriginalText      string             `json:"original_text"`
	FilteredText      string             `json:"filtered_text"`
	ContainsSensitive bool               `json:"contains_sensitive"`
	Matches           []trie.MatchResult `json:"matches,omitempty"`
	ProcessingTime    string             `json:"processing_time,omitempty"`
}

// AddWordRequest 添加敏感词请求
type AddWordRequest struct {
	Word       string `json:"word" binding:"required"`
	Category   string `json:"category"`
	CategoryID uint   `json:"category_id"`
	Level      int    `json:"level" binding:"required,min=1,max=3"`
	Remark     string `json:"remark,omitempty"`
}

// UpdateWordRequest 更新敏感词请求
type UpdateWordRequest struct {
	Word       string `json:"word" binding:"required"`
	Category   string `json:"category"`
	CategoryID uint   `json:"category_id"`
	Level      int    `json:"level" binding:"required,min=1,max=3"`
	Remark     string `json:"remark,omitempty"`
	IsActive   bool   `json:"is_active"`
}

// SearchRequest 搜索请求
type SearchRequest struct {
	Keyword  string `json:"keyword,omitempty"`
	Category string `json:"category,omitempty"`
	Page     int    `json:"page" binding:"min=1"`
	PageSize int    `json:"page_size" binding:"min=1,max=100"`
}

// SearchResponse 搜索响应
type SearchResponse struct {
	Words []models.SensitiveWord `json:"words"`
	Total int64                  `json:"total"`
	Page  int                    `json:"page"`
	Pages int                    `json:"pages"`
}

// BatchAddRequest 批量添加请求
type BatchAddRequest struct {
	Words      []string `json:"words" binding:"required"`
	Category   string   `json:"category"`
	CategoryID uint     `json:"category_id"`
	Level      int      `json:"level" binding:"required,min=1,max=3"`
}

// RegisterRoutes 注册路由
func (h *APIHandler) RegisterRoutes(router *gin.Engine) {
	api := router.Group("/api/v1")
	{
		// 敏感词检查相关 - 不需要认证
		api.POST("/check", h.CheckText)
		api.POST("/filter", h.FilterText)
		api.POST("/replace", h.ReplaceText)

		// 需要认证的路由组
		authApi := api.Group("")
		authApi.Use(middleware.AuthMiddleware())
		{
			// 敏感词管理 - 需要认证
			authApi.GET("/words", h.GetWords)
			authApi.POST("/words", h.AddWord)
			authApi.PUT("/words/:id", h.UpdateWord)
			authApi.DELETE("/words/:id", h.DeleteWord)
			authApi.POST("/words/batch", h.BatchAddWords)

			// 分类管理 - 需要认证
			// authApi.GET("/categories", h.GetCategories) // Moved to CategoryHandler
			authApi.GET("/category-stats", h.GetCategories) // Renamed for stats

			// 系统管理 - 需要认证
			authApi.GET("/stats", h.GetStats)
			authApi.GET("/dashboard-stats", h.GetDashboardStats)
			authApi.POST("/sync", h.SyncNow)
			authApi.GET("/health", h.HealthCheck)
		}
	}
}

// CheckText 检查文本是否包含敏感词
func (h *APIHandler) CheckText(c *gin.Context) {
	h.incrementTotalAPICall()

	var req CheckRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	contains, matches, elapsed := h.filterService.CheckText(req.Text)

	// 如果发现敏感词，增加发现敏感词的计数器
	if contains {
		h.incrementSensitiveFoundCount()
	}

	filteredText, _, _, _ := h.filterService.FilterText(req.Text)
	stats := h.filterService.GetStats()

	response := CheckResponse{
		ContainsSensitive: contains,
		Matches:           matches,
		FilteredText:      filteredText,
		Stats:             stats,
		ProcessingTime:    h.formatProcessingTime(elapsed),
	}

	c.JSON(http.StatusOK, response)
}

// FilterText 过滤文本中的敏感词
func (h *APIHandler) FilterText(c *gin.Context) {
	h.incrementTotalAPICall()

	var req FilterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var filteredText string
	var contains bool
	var matches []trie.MatchResult
	var elapsed time.Duration

	if req.ReplaceChar != "" && len(req.ReplaceChar) > 0 {
		replaceChar := []rune(req.ReplaceChar)[0]
		filteredText, matches, elapsed = h.filterService.ReplaceText(req.Text, replaceChar)
		contains = len(matches) > 0
	} else {
		filteredText, contains, matches, elapsed = h.filterService.FilterText(req.Text)
	}

	// 如果发现敏感词，增加发现敏感词的计数器
	if contains {
		h.incrementSensitiveFoundCount()
	}

	response := FilterResponse{
		OriginalText:      req.Text,
		FilteredText:      filteredText,
		ContainsSensitive: contains,
		Matches:           matches,
		ProcessingTime:    h.formatProcessingTime(elapsed),
	}

	c.JSON(http.StatusOK, response)
}

// ReplaceText 替换文本中的敏感词
func (h *APIHandler) ReplaceText(c *gin.Context) {
	h.incrementTotalAPICall()

	var req FilterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	replaceChar := '*'
	if req.ReplaceChar != "" && len(req.ReplaceChar) > 0 {
		replaceChar = []rune(req.ReplaceChar)[0]
	}

	filteredText, matches, elapsed := h.filterService.ReplaceText(req.Text, replaceChar)

	// 如果发现敏感词，增加发现敏感词的计数器
	if len(matches) > 0 {
		h.incrementSensitiveFoundCount()
	}

	response := FilterResponse{
		OriginalText:      req.Text,
		FilteredText:      filteredText,
		ContainsSensitive: len(matches) > 0,
		Matches:           matches,
		ProcessingTime:    h.formatProcessingTime(elapsed),
	}

	c.JSON(http.StatusOK, response)
}

// GetWords 获取敏感词列表
func (h *APIHandler) GetWords(c *gin.Context) {
	keyword := c.Query("keyword")
	category := c.Query("category")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	words, total, err := h.filterService.SearchWords(keyword, category, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	pages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		pages++
	}

	response := SearchResponse{
		Words: words,
		Total: total,
		Page:  page,
		Pages: pages,
	}

	c.JSON(http.StatusOK, response)
}

// AddWord 添加敏感词
func (h *APIHandler) AddWord(c *gin.Context) {
	var req AddWordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.filterService.AddWord(req.Word, req.CategoryID, req.Category, req.Level, req.Remark); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "敏感词添加成功",
		"word":    req.Word,
	})
}

// UpdateWord 更新敏感词
func (h *APIHandler) UpdateWord(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的ID"})
		return
	}

	var req UpdateWordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.filterService.UpdateWord(uint(id), req.Word, req.CategoryID, req.Category, req.Level, req.Remark, req.IsActive); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "敏感词更新成功",
		"id":      id,
	})
}

// DeleteWord 删除敏感词
func (h *APIHandler) DeleteWord(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的ID"})
		return
	}

	if err := h.filterService.RemoveWord(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "敏感词删除成功",
		"id":      id,
	})
}

// BatchAddWords 批量添加敏感词
func (h *APIHandler) BatchAddWords(c *gin.Context) {
	var req BatchAddRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.filterService.BatchAddWords(req.Words, req.CategoryID, req.Category, req.Level); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":  "批量添加成功",
		"count":    len(req.Words),
		"category": req.Category,
	})
}

// GetCategories 获取所有分类
func (h *APIHandler) GetCategories(c *gin.Context) {
	categories, err := h.filterService.GetCategories()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"categories": categories,
	})
}

// GetStats 获取统计信息
func (h *APIHandler) GetStats(c *gin.Context) {
	stats := h.filterService.GetStats()
	c.JSON(http.StatusOK, gin.H{
		"stats": stats,
	})
}

// GetDashboardStats 获取仪表盘统计信息
func (h *APIHandler) GetDashboardStats(c *gin.Context) {
	// 获取过滤服务统计
	filterStats := h.filterService.GetStats()

	// 获取内存使用统计
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	// 计算内存使用量（MB）- 使用更准确的实际进程内存使用统计
	allocMB := float64(memStats.Alloc) / 1024 / 1024           // 当前分配的堆内存
	totalAllocMB := float64(memStats.TotalAlloc) / 1024 / 1024 // 累计分配的堆内存
	sysMB := float64(memStats.Sys) / 1024 / 1024               // 从系统获取的总内存
	heapSysMB := float64(memStats.HeapSys) / 1024 / 1024       // 堆内存系统使用
	heapInUseMB := float64(memStats.HeapInuse) / 1024 / 1024   // 正在使用的堆内存
	heapAllocMB := float64(memStats.HeapAlloc) / 1024 / 1024   // 堆内存分配

	// 实际进程内存使用：使用Alloc（当前分配的堆内存）作为主要指标
	processMemoryMB := allocMB

	// 获取用户数量（这里需要从数据库获取）
	// 由于user_service没有直接暴露，我们可以通过其他方式获取
	// 暂时返回基本统计
	dashboardStats := map[string]interface{}{
		"sensitive_words": filterStats["memory_word_count"],
		"categories":      len(filterStats["memory_categories"].(map[string]int)),
		"last_sync":       filterStats["last_sync_time"],
		"memory_usage":    fmt.Sprintf("%.2f MB", processMemoryMB),
		"memory_details": map[string]interface{}{
			"process_memory": fmt.Sprintf("%.2f MB", processMemoryMB),
			"heap_in_use":    fmt.Sprintf("%.2f MB", heapInUseMB),
			"heap_alloc":     fmt.Sprintf("%.2f MB", heapAllocMB),
			"total_alloc":    fmt.Sprintf("%.2f MB", totalAllocMB),
			"system_memory":  fmt.Sprintf("%.2f MB", sysMB),
			"heap_system":    fmt.Sprintf("%.2f MB", heapSysMB),
		},
		"start_time":            filterStats["last_sync_time"], // 使用最后同步时间作为启动时间
		"api_calls":             h.getTotalAPICallCount(),      // 返回总API调用次数
		"sensitive_found_calls": h.getSensitiveFoundCount(),    // 返回发现敏感词的API调用次数
		"system_version":        "v1.0.0",
		"system_status":         "正常",
		"database_stats": map[string]interface{}{
			"total_words":    filterStats["database_total_words"],
			"active_words":   filterStats["database_active_words"],
			"inactive_words": filterStats["database_inactive_words"],
		},
		"sync_info": map[string]interface{}{
			"interval":    filterStats["sync_interval"],
			"auto_reload": filterStats["auto_reload"],
		},
	}

	c.JSON(http.StatusOK, gin.H{
		"stats": dashboardStats,
	})
}

// SyncNow 立即同步敏感词
func (h *APIHandler) SyncNow(c *gin.Context) {
	if err := h.filterService.SyncNow(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "同步完成",
		"time":    h.filterService.GetLastSyncTime().Format("2006-01-02 15:04:05"),
	})
}

// HealthCheck 健康检查
func (h *APIHandler) HealthCheck(c *gin.Context) {
	if err := h.filterService.HealthCheck(); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status":  "unhealthy",
			"error":   err.Error(),
			"service": "sensitive-filter",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "sensitive-filter",
		"time":    h.filterService.GetLastSyncTime().Format("2006-01-02 15:04:05"),
	})
}
