package middleware

import (
	"fmt"
	"go-web-demo/pkg/response"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
)

func CasbinAuth(enforcer *casbin.Enforcer) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleID, exists := c.Get("role_id")
		if !exists {
			response.Fail(c, 403, "无权限")
			c.Abort()
			return
		}

		sub := fmt.Sprintf("role_%d", roleID)
		obj := c.Request.URL.Path
		act := c.Request.Method

		ok, err := enforcer.Enforce(sub, obj, act)
		if err != nil || !ok {
			response.Fail(c, 403, "无权限访问该资源")
			c.Abort()
			return
		}
		c.Next()
	}
}
