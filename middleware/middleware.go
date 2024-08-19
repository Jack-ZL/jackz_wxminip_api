package middleware

import (
	"blog_api/db"
	"github.com/gin-gonic/gin"
	"net/http"
)

/**
 * AdminMiddleware
 * @Description: 后台接口中间件
 * @Author: Jazk-Z
 * @param c
 */
func AdminMiddleware(c *gin.Context) {
	token := c.GetHeader("Authorization")
	auid, err := db.RedisGet(token)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusOK, gin.H{
			"code":    50014,
			"message": "token已失效，重新登录",
			"data":    "",
		})
	}
	if auid == "" {
		c.Set("auid", auid)
		c.AbortWithStatusJSON(http.StatusOK, gin.H{
			"code":    50014,
			"message": "token已失效，重新登录",
			"data":    "",
		})
		return
	}

	return
}
