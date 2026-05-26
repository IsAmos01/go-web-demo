package main

import (
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"

	"go-web-demo/internal/config"
	"go-web-demo/internal/handler"
	"go-web-demo/internal/repository"
	"go-web-demo/internal/router"
	"go-web-demo/internal/service"
	"go-web-demo/pkg/database"
	jwtpkg "go-web-demo/pkg/jwt"
	"go-web-demo/pkg/logger"

	_ "go-web-demo/docs"

	"github.com/gin-gonic/gin"
)

// @title Go Web Demo API
// @version 1.0
// @description Go Web Demo 后端API文档
// @host localhost:8080
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	// 1. 加载配置
	cfg, err := config.LoadConfig("./configs/config.yaml")
	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}

	// 2. 初始化日志
	logger.Init(&cfg.Log)

	// 3. 初始化数据库
	db, err := database.Init(&cfg.Database)
	if err != nil {
		log.Fatalf("init database failed: %v", err)
	}

	// 4. 自动迁移
	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("auto migrate failed: %v", err)
	}

	// 5. 初始化JWT工具
	jwtUtil := jwtpkg.NewJWTUtil(cfg.JWT.Secret, cfg.JWT.Expire, cfg.JWT.Issuer)

	// 6. 初始化Repository
	userRepo := repository.NewUserRepository(db)
	roleRepo := repository.NewRoleRepository(db)

	// 7. 初始化Service
	userService := service.NewUserService(userRepo, jwtUtil)
	roleService := service.NewRoleService(roleRepo)

	// 8. 初始化Handler
	userHandler := handler.NewUserHandler(userService)
	roleHandler := handler.NewRoleHandler(roleService)

	// 9. 初始化Gin引擎
	gin.SetMode(cfg.Server.Mode)
	r := gin.New()

	// 10. 注册路由
	router.Setup(r, jwtUtil, userHandler, roleHandler)

	// 11. 启动pprof（仅debug模式）
	if cfg.Server.Mode == "debug" {
		go func() {
			logger.Log.Infof("pprof listening on :6060")
			if err := http.ListenAndServe(":6060", nil); err != nil {
				logger.Log.Errorf("pprof server failed: %v", err)
			}
		}()
	}

	// 12. 启动服务
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	logger.Log.Infof("server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
