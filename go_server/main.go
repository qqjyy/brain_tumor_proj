package main

import (
	"brain/config_loader"
	"brain/database"
	"brain/handler"
	"brain/middleware"
	"brain/service"
	"fmt"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "dev"
	}

	// 1. 加载配置
	config_loader.InitConfig(env)

	// 2. 初始化数据库 (现在会同步 User 和 Task 两张表)
	database.InitDB(config_loader.AppConfig.Database.Name)

	// 3. 初始化 Worker Pool
	service.InitWorkerPool(
		config_loader.AppConfig.Worker.PoolSize,
		config_loader.AppConfig.Worker.QueueSize,
	)

	r := gin.Default()

	// 4. 优化后的 CORS 跨域中间件
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		// 【关键】必须在 Headers 中加入 "X-User-ID"，否则前端传不过来
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, X-User-ID")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	})

	r.Use(middleware.Logger())

	// 5. 路由设置
	v1 := r.Group("/api/v1")
	{
		// --- A. 公开接口 (无需登录) ---
		v1.POST("/register", handler.Register) // 注册
		v1.POST("/login", handler.Login)       // 登录

		// --- B. 受保护接口 (必须登录) ---
		// 使用 authGroup 将需要验证的接口包裹起来
		authGroup := v1.Group("/")
		authGroup.Use(middleware.AuthRequired())
		{
			authGroup.POST("/analyze", handler.AnalyzeImage()) // 提交分析
			authGroup.GET("/task/:id", handler.GetTask)        // 查询结果
			authGroup.GET("/tasks", handler.ListTasks)         // 获取历史列表
		}
	}

	fmt.Printf("NeuroScan AI 服务已启动，监听端口 %s\n", config_loader.AppConfig.Server.Port)
	r.Run(config_loader.AppConfig.Server.Port)
}
