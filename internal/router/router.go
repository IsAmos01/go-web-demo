package router

import (
	"go-web-demo/internal/handler"
	"go-web-demo/internal/middleware"
	jwtpkg "go-web-demo/pkg/jwt"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func Setup(
	r *gin.Engine,
	jwtUtil *jwtpkg.JWTUtil,
	userHandler *handler.UserHandler,
	roleHandler *handler.RoleHandler,
) {
	// 全局中间件
	r.Use(middleware.CORS())
	r.Use(middleware.Logger())
	r.Use(middleware.Recovery())

	// Swagger文档
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1 := r.Group("/api/v1")
	{
		// 公开路由
		v1.POST("/login", userHandler.Login)
		v1.POST("/register", userHandler.Register)

		// 需要认证的路由
		auth := v1.Group("", middleware.JWTAuth(jwtUtil))
		{
			// 用户模块
			users := auth.Group("/users")
			{
				users.GET("", userHandler.ListUsers)
				users.GET("/:id", userHandler.GetUser)
				users.PUT("/:id", userHandler.UpdateUser)
				users.DELETE("/:id", userHandler.DeleteUser)
			}

			// 角色模块
			roles := auth.Group("/roles")
			{
				roles.GET("", roleHandler.ListRoles)
				roles.GET("/:id", roleHandler.GetRole)
				roles.POST("", roleHandler.CreateRole)
				roles.PUT("/:id", roleHandler.UpdateRole)
				roles.DELETE("/:id", roleHandler.DeleteRole)
			}
		}
	}
}
