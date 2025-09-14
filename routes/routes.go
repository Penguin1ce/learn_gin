package routes

import (
	"learn_gin/controllers"
	"learn_gin/middleware"
	"learn_gin/services"

	"github.com/gin-gonic/gin"
)

// SetupRoutes 设置路由
func SetupRoutes(r *gin.Engine) {
	// 添加全局中间件
	r.Use(middleware.RequestLogger()) // 使用更详细的请求日志中间件
	r.Use(middleware.CORS())
	r.Use(gin.Recovery())

	// 初始化服务
	userService := services.NewUserService()

	// 初始化控制器
	homeController := controllers.NewHomeController()
	userController := controllers.NewUserController(userService)

	// 首页路由
	r.GET("/", homeController.Index)

	// API路由组
	api := r.Group("/api")
	{
		// 系统路由
		api.GET("/ping", homeController.Ping)

		// 用户路由
		users := api.Group("/users")
		{
			users.GET("", userController.GetAllUsers)
			users.GET("/:id", userController.GetUserByID)
			users.POST("", userController.CreateUser)
			users.PUT("/:id", userController.UpdateUser)
			users.DELETE("/:id", userController.DeleteUser)
		}
	}
}