package handler

import (
	"net/http"
	"strconv"

	"sensitivefilter/internal/models"
	"sensitivefilter/internal/service"

	"github.com/gin-gonic/gin"
)

// CategoryHandler 分类处理器
type CategoryHandler struct {
	db *service.Database
}

// NewCategoryHandler 创建分类处理器
func NewCategoryHandler(db *service.Database) *CategoryHandler {
	return &CategoryHandler{db: db}
}

// RegisterRoutes 注册路由
func (h *CategoryHandler) RegisterRoutes(router *gin.Engine) {
	api := router.Group("/api/v1/categories")
	{
		api.GET("", h.GetCategories)
		api.POST("", h.CreateCategory)
		api.PUT("/:id", h.UpdateCategory)
		api.DELETE("/:id", h.DeleteCategory)
	}
}

// GetCategories 获取所有分类
func (h *CategoryHandler) GetCategories(c *gin.Context) {
	categories, err := h.db.GetAllCategories()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, categories)
}

// CreateCategoryRequest 创建分类请求
type CreateCategoryRequest struct {
	Name      string `json:"name" binding:"required"`
	Label     string `json:"label" binding:"required"`
	SortOrder int    `json:"sort_order"`
	Remark    string `json:"remark"`
}

// CreateCategory 创建分类
func (h *CategoryHandler) CreateCategory(c *gin.Context) {
	var req CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	category := &models.Category{
		Name:      req.Name,
		Label:     req.Label,
		SortOrder: req.SortOrder,
		Remark:    req.Remark,
	}

	if err := h.db.CreateCategory(category); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, category)
}

// UpdateCategoryRequest 更新分类请求
type UpdateCategoryRequest struct {
	Name      string `json:"name"`
	Label     string `json:"label"`
	SortOrder int    `json:"sort_order"`
	Remark    string `json:"remark"`
}

// UpdateCategory 更新分类
func (h *CategoryHandler) UpdateCategory(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category ID"})
		return
	}

	var req UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	category := &models.Category{
		Name:      req.Name,
		Label:     req.Label,
		SortOrder: req.SortOrder,
		Remark:    req.Remark,
	}

	if err := h.db.UpdateCategory(uint(id), category); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Category updated successfully"})
}

// DeleteCategory 删除分类
func (h *CategoryHandler) DeleteCategory(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category ID"})
		return
	}

	if err := h.db.DeleteCategory(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Category deleted successfully"})
}
