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
 * @Description: 接口路由组
 * @param r
 */
func ApiInit(r *gin.Engine) {
	r.Any("/login", admin.AdminController{}.AdminUserLogin) // 后台登录接口

	// 后台接口路由组
	aApi := r.Group("/admin", middleware.AdminMiddleware)
	{
		aApi.GET("/panel", admin.AdminController{}.AdminDataPanel) // 后台首页数据面板
		aApi.GET("/ptree", admin.PowerController{}.PowerList)      // 后台左侧菜单栏
		aApi.GET("/logout", admin.AdminController{}.AdminLogout)   // 后台退出登录

	}

	// 前端接口路由组
	Api := r.Group("/")
	{
		Api.GET("/index", index.IndexController{}.Index)

	}

}
