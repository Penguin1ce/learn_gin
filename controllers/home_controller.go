package controllers

import (
	"net/http"

	"learn_gin/models"

	"github.com/gin-gonic/gin"

	"learn_gin/logger"
)

// HomeController 首页控制器
type HomeController struct{}

// NewHomeController 创建首页控制器
func NewHomeController() *HomeController {
	return &HomeController{}
}

// Index 首页
// @Summary 首页
// @Description 欢迎页面
// @Tags 首页
// @Accept json
// @Produce json
// @Success 200 {object} models.APIResponse
// @Router / [get]
func (hc *HomeController) Index(c *gin.Context) {
	logger.Info("日志测试")
	c.JSON(http.StatusOK, models.SuccessResponse(gin.H{
		"message": "欢迎使用Gin框架!",
		"version": "1.0.0",
		"docs":    "/api/docs",
	}))
}

// Ping 健康检查
// @Summary 健康检查
// @Description 检查服务是否正常运行
// @Tags 系统
// @Accept json
// @Produce json
// @Success 200 {object} models.APIResponse
// @Router /api/ping [get]
func (hc *HomeController) Ping(c *gin.Context) {
	c.JSON(http.StatusOK, models.SuccessResponse(gin.H{
		"message": "pong",
		"status":  "healthy",
	}))
}
