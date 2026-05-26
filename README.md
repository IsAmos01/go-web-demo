# Go Web Demo

一个基于 Go 语言的后端项目脚手架，采用分层架构设计，适合快速开发 RESTful API 服务。

## 技术栈

| 组件 | 技术选型 |
|------|----------|
| Web框架 | Gin v1.9+ |
| ORM | GORM v1.25+ |
| 数据库 | MySQL 8.0+ |
| 认证 | JWT (golang-jwt/jwt/v5) |
| 权限 | Casbin v2 (RBAC) |
| 配置 | Viper |
| 日志 | Zap + Lumberjack (日志轮转) |
| API文档 | Swagger (swaggo) |
| 性能分析 | pprof |

## 项目结构

```
├── cmd/main.go              # 入口，手动依赖注入
├── configs/
│   ├── config.yaml          # 统一配置文件
│   └── rbac_model.conf      # Casbin RBAC模型
├── docs/                    # Swagger自动生成的文档
├── internal/
│   ├── config/              # 配置结构体
│   ├── handler/             # HTTP处理层（参数绑定+调用service）
│   ├── service/             # 业务逻辑层
│   ├── repository/          # 数据访问层（封装GORM）
│   ├── model/               # 数据模型（GORM结构体）
│   ├── middleware/          # 中间件（JWT、Casbin、CORS、日志、Recovery）
│   └── router/              # 统一路由注册
├── pkg/
│   ├── database/            # MySQL初始化 + AutoMigrate
│   ├── jwt/                 # JWT工具
│   ├── logger/              # Zap日志初始化
│   ├── response/            # 统一响应结构
│   ├── utils/               # 通用工具
│   └── workerpool/          # 高性能协程池
└── scripts/init.sql         # 数据库初始化SQL
```

## 快速开始

### 前置要求

- Go 1.24+
- MySQL 8.0+

### 1. 克隆项目

```bash
git clone https://github.com/你的用户名/go-web-demo.git
cd go-web-demo
```

### 2. 配置数据库

修改 `configs/config.yaml` 中的数据库连接信息：

```yaml
database:
  host: 127.0.0.1
  port: 3306
  username: root
  password: your_password
  dbname: demodb
```

创建数据库：

```bash
mysql -u root -p < scripts/init.sql
```

### 3. 安装依赖

```bash
go mod tidy
```

### 4. 运行

```bash
go run cmd/main.go
```

服务启动后：

- API 地址：http://localhost:8080
- Swagger 文档：http://localhost:8080/swagger/index.html
- pprof（debug模式）：http://localhost:6060/debug/pprof/

## API 接口

| 方法 | 路径 | 说明 | 认证 |
|------|------|------|------|
| POST | /api/v1/login | 用户登录 | ✗ |
| POST | /api/v1/register | 用户注册 | ✗ |
| GET | /api/v1/users | 用户列表 | ✓ |
| GET | /api/v1/users/:id | 用户详情 | ✓ |
| PUT | /api/v1/users/:id | 更新用户 | ✓ |
| DELETE | /api/v1/users/:id | 删除用户 | ✓ |
| GET | /api/v1/roles | 角色列表 | ✓ |
| GET | /api/v1/roles/:id | 角色详情 | ✓ |
| POST | /api/v1/roles | 创建角色 | ✓ |
| PUT | /api/v1/roles/:id | 更新角色 | ✓ |
| DELETE | /api/v1/roles/:id | 删除角色 | ✓ |

> 认证接口需在请求头携带 `Authorization: Bearer <token>`

## 重新生成 Swagger 文档

```bash
swag init -g cmd/main.go -o docs
```

## 日志

日志文件保存在 `./logs/` 目录下，单个文件超过 5MB 自动轮转，最多保留 30 个备份文件。

## License

MIT
