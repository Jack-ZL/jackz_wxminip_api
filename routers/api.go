package routers

import (
	"blog_api/controllers"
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
	r.Any("/login", controllers.AdminController{}.AdminUserLogin) // 后台登录接口

	// 后台接口路由组
	aApi := r.Group("/admin", middleware.AdminMiddleware)
	{
		aApi.GET("/panel", controllers.AdminController{}.AdminDataPanel) // 后台首页数据面板
		aApi.GET("/ptree", controllers.PowerController{}.PowerList)      // 后台左侧菜单栏
		aApi.GET("/logout", controllers.AdminController{}.AdminLogout)   // 后台退出登录

	}

	// 前端接口路由组
	Api := r.Group("/i")
	{
		Api.GET("/catree", controllers.CategoryController{}.IndexCatTree)
		Api.GET("/labels", controllers.LabelController{}.IndexLabel)
		Api.GET("/hotart", controllers.ArticleController{}.IndexHotArticleList)
		Api.GET("/artcat", controllers.ArticleController{}.IndexArticleListByCat)
		Api.GET("/breadcrumb", controllers.CategoryController{}.IndexCatBreadcrumb)
		Api.GET("/art_click", controllers.ArticleController{}.IndexArticleClick)

	}

}
