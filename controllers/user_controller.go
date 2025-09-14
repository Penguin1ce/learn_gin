package controllers

import (
	"net/http"
	"strconv"

	"learn_gin/models"
	"learn_gin/services"

	"github.com/gin-gonic/gin"
)

// UserController 用户控制器
type UserController struct {
	userService services.UserService
}

// NewUserController 创建用户控制器
func NewUserController(userService services.UserService) *UserController {
	return &UserController{
		userService: userService,
	}
}

// GetAllUsers 获取所有用户
// @Summary 获取所有用户
// @Description 获取系统中所有用户列表
// @Tags 用户管理
// @Accept json
// @Produce json
// @Success 200 {object} models.APIResponse
// @Router /api/users [get]
func (uc *UserController) GetAllUsers(c *gin.Context) {
	users, err := uc.userService.GetAllUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse(500, "获取用户列表失败", err))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(gin.H{
		"users": users,
	}))
}

// GetUserByID 根据ID获取用户
// @Summary 根据ID获取用户
// @Description 根据用户ID获取用户详细信息
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} models.APIResponse
// @Failure 404 {object} models.APIResponse
// @Router /api/users/{id} [get]
func (uc *UserController) GetUserByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "无效的用户ID", err))
		return
	}

	user, err := uc.userService.GetUserByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse(404, "用户不存在", err))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(gin.H{
		"user": user,
	}))
}

// CreateUser 创建用户
// @Summary 创建用户
// @Description 创建新用户
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param user body models.CreateUserRequest true "用户信息"
// @Success 201 {object} models.APIResponse
// @Failure 400 {object} models.APIResponse
// @Router /api/users [post]
func (uc *UserController) CreateUser(c *gin.Context) {
	var req models.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "请求参数错误", err))
		return
	}

	// 验证请求参数
	if req.Name == "" || req.Email == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "用户名和邮箱不能为空", nil))
		return
	}

	user, err := uc.userService.CreateUser(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "创建用户失败", err))
		return
	}

	c.JSON(http.StatusCreated, models.SuccessResponse(gin.H{
		"message": "用户创建成功",
		"user":    user,
	}))
}

// UpdateUser 更新用户
// @Summary 更新用户
// @Description 更新用户信息
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Param user body models.UpdateUserRequest true "用户信息"
// @Success 200 {object} models.APIResponse
// @Failure 400 {object} models.APIResponse
// @Failure 404 {object} models.APIResponse
// @Router /api/users/{id} [put]
func (uc *UserController) UpdateUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "无效的用户ID", err))
		return
	}

	var req models.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "请求参数错误", err))
		return
	}

	user, err := uc.userService.UpdateUser(uint(id), req)
	if err != nil {
		if err.Error() == "用户不存在" {
			c.JSON(http.StatusNotFound, models.ErrorResponse(404, "用户不存在", err))
		} else {
			c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "更新用户失败", err))
		}
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(gin.H{
		"message": "用户更新成功",
		"user":    user,
	}))
}

// DeleteUser 删除用户
// @Summary 删除用户
// @Description 删除指定用户
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} models.APIResponse
// @Failure 404 {object} models.APIResponse
// @Router /api/users/{id} [delete]
func (uc *UserController) DeleteUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "无效的用户ID", err))
		return
	}

	err = uc.userService.DeleteUser(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse(404, "用户不存在", err))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(gin.H{
		"message": "用户删除成功",
	}))
}
