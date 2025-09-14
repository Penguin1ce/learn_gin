# 日志系统使用指南

本项目使用 `logrus` 作为日志库，提供了结构化日志、多级别日志、多种输出格式等功能。

## 日志配置

### 环境变量配置

```bash
# 日志级别: debug, info, warn, error, fatal, panic
LOG_LEVEL=info

# 日志格式: json, text
LOG_FORMAT=json

# 日志输出: stdout, stderr, 或文件路径
LOG_OUTPUT=stdout
# LOG_OUTPUT=./logs/app.log  # 输出到文件
```

### 配置文件示例

```bash
# 开发环境
LOG_LEVEL=debug
LOG_FORMAT=text
LOG_OUTPUT=stdout

# 生产环境
LOG_LEVEL=info
LOG_FORMAT=json
LOG_OUTPUT=./logs/app.log
```

## 日志使用方式

### 1. 基本日志记录

```go
import "learn_gin/logger"

// 基本日志
logger.Info("这是一条信息日志")
logger.Error("这是一条错误日志")
logger.Debug("这是一条调试日志")
logger.Warn("这是一条警告日志")

// 格式化日志
logger.Infof("用户 %s 登录成功", username)
logger.Errorf("数据库连接失败: %v", err)
```

### 2. 结构化日志

```go
// 添加单个字段
logger.WithField("user_id", 123).Info("用户操作")

// 添加多个字段
logger.WithFields(map[string]interface{}{
    "user_id": 123,
    "action":  "login",
    "ip":      "192.168.1.1",
}).Info("用户登录")

// 添加错误信息
logger.WithError(err).Error("操作失败")
```

### 3. 在控制器中使用日志

```go
func (uc *UserController) CreateUser(c *gin.Context) {
    // 记录请求开始
    logger.WithField("endpoint", "CreateUser").Info("开始创建用户")
    
    var req models.CreateUserRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        logger.WithError(err).Error("请求参数绑定失败")
        c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "请求参数错误", err))
        return
    }

    // 记录业务逻辑
    logger.WithFields(map[string]interface{}{
        "name":  req.Name,
        "email": req.Email,
    }).Info("开始创建用户")

    user, err := uc.userService.CreateUser(req)
    if err != nil {
        logger.WithError(err).WithFields(map[string]interface{}{
            "name":  req.Name,
            "email": req.Email,
        }).Error("创建用户失败")
        c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "创建用户失败", err))
        return
    }

    // 记录成功结果
    logger.WithFields(map[string]interface{}{
        "user_id": user.ID,
        "name":    user.Name,
        "email":   user.Email,
    }).Info("用户创建成功")

    c.JSON(http.StatusCreated, models.SuccessResponse(gin.H{
        "message": "用户创建成功",
        "user":    user,
    }))
}
```

### 4. 在服务层中使用日志

```go
func (s *userService) CreateUser(req models.CreateUserRequest) (*models.UserResponse, error) {
    logger.WithFields(map[string]interface{}{
        "name":  req.Name,
        "email": req.Email,
    }).Info("服务层：开始创建用户")

    // 业务逻辑...
    
    logger.WithFields(map[string]interface{}{
        "user_id": response.ID,
        "name":    response.Name,
        "email":   response.Email,
    }).Info("服务层：用户创建成功")

    return &response, nil
}
```

## 日志级别说明

| 级别 | 用途 | 示例 |
|------|------|------|
| `Debug` | 调试信息，开发时使用 | 变量值、函数调用路径 |
| `Info` | 一般信息，记录程序运行状态 | 用户操作、业务流程 |
| `Warn` | 警告信息，不影响程序运行 | 配置问题、性能警告 |
| `Error` | 错误信息，程序可以继续运行 | 业务逻辑错误、外部服务错误 |
| `Fatal` | 致命错误，程序无法继续运行 | 数据库连接失败、配置错误 |

## 日志格式

### JSON 格式（生产环境推荐）

```json
{
  "level": "info",
  "msg": "用户创建成功",
  "time": "2024-01-15T10:30:00Z",
  "user_id": 123,
  "name": "张三",
  "email": "zhangsan@example.com"
}
```

### 文本格式（开发环境推荐）

```
2024-01-15 10:30:00 INFO 用户创建成功 user_id=123 name=张三 email=zhangsan@example.com
```

## 日志轮转

项目提供了简单的日志轮转功能：

```go
// 当日志文件超过10MB时，自动轮转
// 轮转后的文件名格式: app.log.20240115-103000
```

## 最佳实践

### 1. 日志级别选择

- **Debug**: 仅在开发环境使用，记录详细的调试信息
- **Info**: 记录重要的业务操作和系统状态
- **Warn**: 记录潜在问题，不影响业务正常运行
- **Error**: 记录错误信息，需要关注和修复
- **Fatal**: 记录致命错误，程序无法继续运行

### 2. 结构化日志

```go
// 好的做法：使用结构化字段
logger.WithFields(map[string]interface{}{
    "user_id": userID,
    "action":  "create_user",
    "result":  "success",
}).Info("用户创建成功")

// 避免：使用字符串拼接
logger.Info(fmt.Sprintf("用户 %d 创建成功", userID))
```

### 3. 敏感信息处理

```go
// 避免记录敏感信息
logger.WithField("password", password).Info("用户登录") // ❌ 错误

// 正确的做法
logger.WithFields(map[string]interface{}{
    "user_id": userID,
    "action":  "login",
}).Info("用户登录") // ✅ 正确
```

### 4. 错误日志

```go
// 记录错误时包含上下文信息
logger.WithError(err).WithFields(map[string]interface{}{
    "user_id": userID,
    "action":  "create_user",
}).Error("创建用户失败")
```

### 5. 性能考虑

```go
// 避免在循环中频繁记录日志
for _, user := range users {
    logger.WithField("user_id", user.ID).Debug("处理用户") // ❌ 可能影响性能
}

// 批量处理时记录汇总信息
logger.WithField("user_count", len(users)).Info("开始批量处理用户")
```

## 监控和告警

在生产环境中，建议：

1. **日志聚合**: 使用 ELK Stack、Fluentd 等工具收集日志
2. **监控告警**: 基于错误日志设置告警规则
3. **性能监控**: 监控日志输出性能，避免影响业务
4. **日志分析**: 定期分析日志，发现潜在问题

## 示例：完整的日志记录流程

```go
func (uc *UserController) CreateUser(c *gin.Context) {
    // 1. 记录请求开始
    logger.WithField("endpoint", "CreateUser").Info("API请求开始")
    
    // 2. 参数验证
    var req models.CreateUserRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        logger.WithError(err).Error("请求参数验证失败")
        c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "请求参数错误", err))
        return
    }

    // 3. 业务逻辑
    logger.WithFields(map[string]interface{}{
        "name":  req.Name,
        "email": req.Email,
    }).Info("开始处理用户创建请求")

    user, err := uc.userService.CreateUser(req)
    if err != nil {
        logger.WithError(err).WithFields(map[string]interface{}{
            "name":  req.Name,
            "email": req.Email,
        }).Error("用户创建失败")
        c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "创建用户失败", err))
        return
    }

    // 4. 记录成功结果
    logger.WithFields(map[string]interface{}{
        "user_id": user.ID,
        "name":    user.Name,
        "email":   user.Email,
    }).Info("用户创建成功")

    c.JSON(http.StatusCreated, models.SuccessResponse(gin.H{
        "message": "用户创建成功",
        "user":    user,
    }))
}
```

这样的日志记录方式可以帮助你：

- **调试问题**: 通过详细的日志快速定位问题
- **监控业务**: 了解系统的运行状态和业务指标
- **性能分析**: 分析系统性能瓶颈
- **安全审计**: 记录用户操作，便于安全审计
- **运维支持**: 为运维人员提供系统运行信息