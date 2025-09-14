# Gin 学习项目 - 企业级分层架构

这是一个使用 Gin 框架创建的企业级 Web 服务器项目，采用类似 SpringBoot 的分层架构设计。

## 项目特性

- **分层架构**: Controller-Service-Model 三层架构
- **统一响应格式**: 标准化的 API 响应结构
- **配置管理**: 环境变量配置支持
- **中间件支持**: CORS、日志、恢复等中间件
- **用户管理 API**: 完整的 CRUD 操作
- **错误处理**: 统一的错误处理机制

## 项目结构

```
learn_gin/
├── main.go                 # 主程序入口
├── go.mod                  # Go 模块文件
├── go.sum                  # 依赖校验文件
├── .env.example           # 环境变量示例
├── config/                 # 配置管理
│   └── config.go
├── controllers/            # 控制器层
│   ├── home_controller.go
│   └── user_controller.go
├── services/               # 服务层
│   └── user_service.go
├── models/                 # 数据模型
│   ├── user.go
│   └── response.go
├── middleware/             # 中间件
│   ├── cors.go
│   └── logger.go
├── routes/                 # 路由配置
│   └── routes.go
└── utils/                  # 工具函数
```

## 架构说明

### 1. Controller 层 (控制器层)
- 处理 HTTP 请求和响应
- 参数验证和绑定
- 调用 Service 层处理业务逻辑
- 返回统一的响应格式

### 2. Service 层 (服务层)
- 处理业务逻辑
- 数据验证和处理
- 调用数据访问层（未来可扩展）
- 事务管理

### 3. Model 层 (模型层)
- 定义数据结构
- 数据验证规则
- 响应格式定义

### 4. Config 层 (配置层)
- 环境变量管理
- 应用配置加载
- 不同环境配置支持

### 5. Middleware 层 (中间件层)
- 跨域处理
- 日志记录
- 错误恢复
- 认证授权（可扩展）

## 快速开始

### 1. 安装依赖

```bash
go mod tidy
```

### 2. 配置环境变量

```bash
cp .env.example .env
# 根据需要修改 .env 文件
```

### 3. 运行服务器

```bash
go run main.go
```

服务器将在 `http://localhost:8080` 启动。

## API 端点

### 系统接口

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | `/` | 首页 |
| GET | `/api/ping` | 健康检查 |

### 用户管理接口

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | `/api/users` | 获取用户列表 |
| GET | `/api/users/{id}` | 获取指定用户 |
| POST | `/api/users` | 创建新用户 |
| PUT | `/api/users/{id}` | 更新用户信息 |
| DELETE | `/api/users/{id}` | 删除用户 |

## API 使用示例

### 获取用户列表
```bash
curl http://localhost:8080/api/users
```

### 创建新用户
```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"name":"张三","email":"zhangsan@example.com"}'
```

### 获取指定用户
```bash
curl http://localhost:8080/api/users/1
```

### 更新用户信息
```bash
curl -X PUT http://localhost:8080/api/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"张三三","email":"zhangsansan@example.com"}'
```

### 删除用户
```bash
curl -X DELETE http://localhost:8080/api/users/1
```

## 响应格式

### 成功响应
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "users": [...]
  }
}
```

### 错误响应
```json
{
  "code": 400,
  "message": "请求参数错误",
  "error": "详细错误信息"
}
```

## 环境变量配置

| 变量名 | 默认值 | 描述 |
|--------|--------|------|
| SERVER_HOST | localhost | 服务器主机 |
| SERVER_PORT | 8080 | 服务器端口 |
| GIN_MODE | debug | Gin 运行模式 |
| DB_HOST | localhost | 数据库主机 |
| DB_PORT | 3306 | 数据库端口 |
| DB_USERNAME | root | 数据库用户名 |
| DB_PASSWORD | | 数据库密码 |
| DB_DATABASE | learn_gin | 数据库名称 |
| LOG_LEVEL | info | 日志级别 |

## 学习要点

1. **分层架构设计**: Controller-Service-Model 三层架构
2. **依赖注入**: 服务层的依赖注入模式
3. **统一响应格式**: 标准化的 API 响应结构
4. **配置管理**: 环境变量配置管理
5. **中间件使用**: CORS、日志、错误处理中间件
6. **错误处理**: 统一的错误处理机制
7. **参数验证**: 请求参数验证和绑定

## 扩展建议

- [ ] 集成数据库（GORM）
- [ ] 添加用户认证和授权
- [ ] 集成 Swagger 文档
- [ ] 添加单元测试
- [ ] 添加 Docker 支持
- [ ] 集成 Redis 缓存
- [ ] 添加日志文件输出
- [ ] 添加性能监控