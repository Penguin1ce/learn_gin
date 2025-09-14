package main

import (
	"fmt"
	"log"

	"learn_gin/config"
	"learn_gin/logger"
	"learn_gin/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// 加载 .env 文件（如果存在）
	if err := godotenv.Load(); err != nil {
		log.Println("没有找到 .env 文件，使用默认配置")
	}

	// 加载配置
	cfg := config.Load()

	// 初始化日志系统
	if err := logger.Init(cfg); err != nil {
		log.Fatal("日志系统初始化失败:", err)
	}

	// 设置Gin模式
	gin.SetMode(cfg.Server.Mode)

	// 创建Gin路由器
	r := gin.New()

	// 设置路由
	routes.SetupRoutes(r)

	// 启动服务器
	addr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	logger.WithFields(map[string]interface{}{
		"host": addr,
		"mode": cfg.Server.Mode,
	}).Info("服务器启动")

	if err := r.Run(addr); err != nil {
		logger.WithError(err).Fatal("服务器启动失败")
	}
}
