package routers

import (
	"blog_api/controllers/admin"
	"blog_api/controllers/index"
	"blog_api/middleware"
	"github.com/gin-gonic/gin"
)

/**
 * ApiInit
 * Author: Jazk-Z
 * @Description: 后台接口路由组
 * @param r
 */
func ApiInit( r *gin.Engine)  {
	aApi := r.Group("/admin", middleware.Admin)
	{
		aApi.GET("/login", admin.UserController{}.AdminUserLogin)
		aApi.GET("/index", admin.IndexController{}.AdminIndex)

	}

	Api := r.Group("/")
	{
		Api.GET("/index", index.IndexController{}.Index)

	}

}