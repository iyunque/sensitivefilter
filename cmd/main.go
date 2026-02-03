package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"sensitivefilter/config"
	"sensitivefilter/internal/handler"
	"sensitivefilter/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig("")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 检查环境变量PORT
	if envPort := os.Getenv("PORT"); envPort != "" {
		if port, err := strconv.Atoi(envPort); err == nil && port > 0 {
			cfg.Server.Port = port
		}
	}

	cfg.PrintConfig()

	// 设置Gin模式
	if cfg.Server.IsDebugMode() {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	// 创建Gin引擎
	router := gin.Default()

	// 添加中间件
	setupMiddleware(router, cfg)

	// 初始化数据库
	db, err := service.NewDatabase(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// 创建测试数据（仅用于演示）
	if cfg.Server.IsDebugMode() {
		if err := db.CreateTestData(); err != nil {
			log.Printf("Warning: failed to create test data: %v", err)
		}
	}

	// 初始化用户服务
	userService := service.NewUserService(db.DB)

	// 创建默认管理员用户
	if err := userService.CreateAdminUser(); err != nil {
		log.Printf("Warning: failed to create admin user: %v", err)
	}

	// 初始化过滤服务
	filterConfig := &service.Config{
		SyncInterval: cfg.Filter.SyncInterval,
		AutoReload:   cfg.Filter.AutoReload,
	}

	filterService, err := service.NewFilterService(db, filterConfig)
	if err != nil {
		log.Fatalf("Failed to create filter service: %v", err)
	}
	defer filterService.Stop()

	// 初始化API处理器
	apiHandler := handler.NewAPIHandler(filterService)
	apiHandler.RegisterRoutes(router)

	// 初始化分类处理器
	categoryHandler := handler.NewCategoryHandler(db)
	categoryHandler.RegisterRoutes(router)

	// 初始化用户处理器
	userHandler := handler.NewUserHandler(userService)
	userHandler.RegisterRoutes(router)

	// 注意：所有路由已经在apiHandler.RegisterRoutes和userHandler.RegisterRoutes中注册
	// 认证中间件已经在处理器内部处理

	// 静态文件服务 - 提供前端静态资源
	router.Static("/static", "web/dist")

	// 处理前端路由 - 所有非API请求返回index.html
	router.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path

		// 如果是API请求，返回404
		if strings.HasPrefix(path, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "API endpoint not found",
			})
			return
		}

		// 如果是静态资源请求，尝试提供文件
		if strings.HasPrefix(path, "/static/") {
			// 移除/static前缀
			filePath := strings.TrimPrefix(path, "/static")
			c.File("web/dist" + filePath)
			return
		}

		// 否则返回前端页面
		c.File("web/dist/index.html")
	})

	// 创建HTTP服务器
	srv := &http.Server{
		Addr:         ":" + strconv.Itoa(cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
	}

	// 启动服务器
	go func() {
		log.Printf("Server starting on port %d", cfg.Server.Port)
		log.Printf("Web interface available at: http://localhost:%d", cfg.Server.Port)
		log.Printf("API available at: http://localhost:%d/api/v1", cfg.Server.Port)
		log.Printf("Default admin credentials: admin / admin123")
		log.Printf("Frontend is embedded in the executable")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// 优雅关闭
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

// setupMiddleware 设置中间件
func setupMiddleware(router *gin.Engine, cfg *config.Config) {
	// 恢复panic
	router.Use(gin.Recovery())

	// 日志中间件
	router.Use(gin.Logger())

	// CORS中间件
	if cfg.API.EnableCORS {
		router.Use(corsMiddleware())
	}
}

// corsMiddleware CORS中间件
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
