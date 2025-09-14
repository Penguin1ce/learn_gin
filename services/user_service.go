package services

import (
	"errors"
	"learn_gin/logger"
	"learn_gin/models"
	"time"
)

// UserService 用户服务接口
type UserService interface {
	GetAllUsers() ([]models.UserResponse, error)
	GetUserByID(id uint) (*models.UserResponse, error)
	CreateUser(req models.CreateUserRequest) (*models.UserResponse, error)
	UpdateUser(id uint, req models.UpdateUserRequest) (*models.UserResponse, error)
	DeleteUser(id uint) error
}

// userService 用户服务实现
type userService struct {
	// 这里将来可以注入数据库连接
	users []models.User
}

// NewUserService 创建用户服务实例
func NewUserService() UserService {
	// 初始化一些示例数据
	users := []models.User{
		{
			ID:        1,
			Name:      "张三",
			Email:     "zhangsan@example.com",
			CreatedAt: time.Now().Add(-24 * time.Hour),
			UpdatedAt: time.Now().Add(-24 * time.Hour),
		},
		{
			ID:        2,
			Name:      "李四",
			Email:     "lisi@example.com",
			CreatedAt: time.Now().Add(-12 * time.Hour),
			UpdatedAt: time.Now().Add(-12 * time.Hour),
		},
		{
			ID:        3,
			Name:      "王五",
			Email:     "wangwu@example.com",
			CreatedAt: time.Now().Add(-6 * time.Hour),
			UpdatedAt: time.Now().Add(-6 * time.Hour),
		},
	}

	return &userService{
		users: users,
	}
}

// GetAllUsers 获取所有用户
func (s *userService) GetAllUsers() ([]models.UserResponse, error) {
	var responses []models.UserResponse
	for _, user := range s.users {
		responses = append(responses, user.ToResponse())
	}
	return responses, nil
}

// GetUserByID 根据ID获取用户
func (s *userService) GetUserByID(id uint) (*models.UserResponse, error) {
	for _, user := range s.users {
		if user.ID == id {
			response := user.ToResponse()
			return &response, nil
		}
	}
	return nil, errors.New("用户不存在")
}

// CreateUser 创建用户
func (s *userService) CreateUser(req models.CreateUserRequest) (*models.UserResponse, error) {
	logger.WithFields(map[string]interface{}{
		"name":  req.Name,
		"email": req.Email,
	}).Info("服务层：开始创建用户")

	// 检查邮箱是否已存在
	for _, user := range s.users {
		if user.Email == req.Email {
			logger.WithField("email", req.Email).Warn("服务层：邮箱已存在")
			return nil, errors.New("邮箱已存在")
		}
	}

	// 创建新用户
	newUser := models.User{
		ID:        uint(len(s.users) + 1),
		Name:      req.Name,
		Email:     req.Email,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	s.users = append(s.users, newUser)
	response := newUser.ToResponse()

	logger.WithFields(map[string]interface{}{
		"user_id": response.ID,
		"name":    response.Name,
		"email":   response.Email,
	}).Info("服务层：用户创建成功")

	return &response, nil
}

// UpdateUser 更新用户
func (s *userService) UpdateUser(id uint, req models.UpdateUserRequest) (*models.UserResponse, error) {
	for i, user := range s.users {
		if user.ID == id {
			// 更新用户信息
			if req.Name != "" {
				s.users[i].Name = req.Name
			}
			if req.Email != "" {
				// 检查邮箱是否已被其他用户使用
				for j, otherUser := range s.users {
					if otherUser.Email == req.Email && j != i {
						return nil, errors.New("邮箱已被其他用户使用")
					}
				}
				s.users[i].Email = req.Email
			}
			s.users[i].UpdatedAt = time.Now()

			response := s.users[i].ToResponse()
			return &response, nil
		}
	}
	return nil, errors.New("用户不存在")
}

// DeleteUser 删除用户
func (s *userService) DeleteUser(id uint) error {
	for i, user := range s.users {
		if user.ID == id {
			// 删除用户
			s.users = append(s.users[:i], s.users[i+1:]...)
			return nil
		}
	}
	return errors.New("用户不存在")
}
