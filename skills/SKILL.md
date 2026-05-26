---
name: go-web-scaffold
description: Primary skill for generating new production-grade Go web backend projects based on the latest code from https://github.com/IsAmos01/go-web-demo. When user asks to "generate a new Go web project", "create xxx system using go-web-scaffold", or similar, use this skill + current repo structure as the canonical template. Maintains strict clean architecture (Gin + GORM + Casbin RBAC + JWT + Viper + Zap).
version: 1.1.0
author: Hermes Agent + 高强
license: MIT
metadata:
  hermes:
    tags: [golang, gin, gorm, casbin, project-generator, clean-architecture, scaffold]
    related_skills: [github-pr-workflow, requesting-code-review, systematic-debugging, writing-plans, github-repo-management]
---

# Go Web Scaffold (Project Generator)

## Overview

本 Skill 是 **go-web-demo 项目生成器** 的核心指导文档。

它的主要职责是：**当用户要求生成新的 Go Web 项目时，严格以 https://github.com/IsAmos01/go-web-demo 仓库的最新代码结构、规范和最佳实践为模板，生成高质量、可直接运行的生产级后端项目**。

由于作者（高强）会持续优化 `go-web-demo` 仓库，本 Skill 会同步更新，始终代表当前最高标准的项目模板。

**核心原则**：所有新生成的 Go Web 项目架构必须与当前 go-web-demo **完全一致**，包括分层、命名规范、中间件使用、配置方式、响应结构、日志规范等。

## When to Use (最重要)

**主要触发词（必须立即加载本 Skill）：**
- “使用 go-web-scaffold 生成一个新项目”
- “基于 go-web-demo / 最新模板 生成 xxx 系统”
- “帮我创建一个 Go Web 项目，要包含 xxx 功能”
- “新建一个工业/设备/物联网/数字孪生相关的后端项目”

**辅助用途：**
- 在现有项目中新增业务模块（必须遵循本 Skill 定义的四层结构）
- 对基于此脚手架的项目进行代码审查
- 讲解该架构的设计思路和最佳实践

**不要用于：**
- 极简的教学 CRUD 项目（本模板偏向生产级）
- 完全不同技术栈（如 Fiber、Echo、纯 HTTP）的项目

## 项目当前技术栈（以最新仓库为准）

- **Web 框架**：Gin v1.9+
- **ORM**：GORM v1.25+
- **数据库**：MySQL 8.0+
- **认证**：JWT (golang-jwt/jwt/v5)
- **权限**：Casbin v2 (RBAC + 策略文件)
- **配置**：Viper (config.yaml 集中管理)
- **日志**：Zap + Lumberjack (自动轮转)
- **API 文档**：Swaggo Swagger
- **其他**：统一响应结构、协程池、中间件 (JWT, Casbin, CORS, Logger, Recovery)、pprof

## 生成新项目时的标准流程（必须严格遵守）

1. **确认最新模板**：以当前 https://github.com/IsAmos01/go-web-demo 最新结构为基准
2. **项目命名**：修改 module 名、所有 import 路径、配置文件中的应用名称
3. **生成完整结构**：必须包含 cmd/, internal/(config, handler, service, repository, model, middleware, router), pkg/, configs/, docs/, scripts/ 等目录
4. **包含基础模块**：默认生成 User + Role + 权限管理模块（含登录、注册、Casbin 策略）
5. **根据用户需求扩展**：按需添加业务模块、Redis、Kafka、文件上传、Excel 处理、Kubernetes 部署文件等
6. **提供完整交付物**：
   - 项目完整目录结构
   - 关键文件代码
   - configs/config.yaml 示例
   - README.md (包含启动步骤、API列表、后续开发指南)
   - 启动命令和 Swagger 地址

## 新增业务模块标准四层模板

当需要新增业务（如 Device、Alarm、Sensor 等）时，必须按以下结构生成：

- `internal/model/{entity}.go`
- `internal/repository/{entity}_repository.go`
- `internal/service/{entity}_service.go`
- `internal/handler/{entity}_handler.go`
- 在 `internal/router/router.go` 中注册路由
- 必要时更新 Casbin 策略

**严禁** 在 Handler 中写业务逻辑或直接操作数据库。

## 核心设计原则 (所有生成的项目必须遵守)

1. 严格四层分层：Handler → Service → Repository → Model
2. 所有响应必须使用 `pkg/response` 中的统一结构
3. 配置全部通过 Viper + internal/config 读取，禁止散弹式 getenv
4. 所有需要权限的接口必须添加 Casbin 中间件
5. 重要业务日志必须使用结构化日志 + trace 信息
6. Swagger 注释必须完整，每次新增接口后执行 `swag init`
7. 错误处理规范化（推荐使用自定义 error 类型）
8. 耗时操作优先使用 pkg/workerpool 中的协程池

## Common Pitfalls (生成时要主动避免)

- 在 Handler 层写复杂业务逻辑
- 忘记更新 module 名和 import 路径
- 把 Casbin 策略硬编码在代码中而不是使用策略文件
- 不写或不更新 Swagger 注释
- 直接在 Service 返回 gin 相关类型
- 配置信息散落在多个文件中

## Verification Checklist (生成完成后必须自检)

- [ ] module 名和所有 import 已全局替换
- [ ] 项目可正常 `go run cmd/main.go`
- [ ] Swagger 文档可正常访问
- [ ] JWT 登录 + Casbin 权限校验正常工作
- [ ] 代码完全遵循四层架构，无分层污染
- [ ] 配置文件使用 Viper 集中管理
- [ ] 包含清晰的 README 和启动说明

---

**使用约定**：以后用户只要提到“go-web-scaffold”、“基于 go-web-demo 生成”、“新建 Go Web 项目”等关键词，你必须加载本 Skill，并按照最新 go-web-demo 仓库的标准生成高质量项目代码。

此 Skill 会随 go-web-demo 仓库的优化而持续更新。
