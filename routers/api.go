package routers

import (
	"blog_api/handler"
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
	r.POST("/login", handler.AdminService{}.AdminUserLogin)             // 后台登录接口
	r.GET("/set/getbykey", handler.SetService{}.Get)                    // 获取设置
	r.POST("/pr/pvccheck", handler.PersonalResumeUrlService{}.PvcCheck) // 校验简历页面链接的有效性
	r.GET("/admin/logout", handler.AdminService{}.AdminLogout)          // 后台退出登录

	// 后台接口路由组
	aApi := r.Group("/admin", middleware.AdminMiddleware)
	{
		aApi.GET("/panel", handler.AdminService{}.AdminDataPanel)                     // 后台首页数据面板
		aApi.GET("/ptree", handler.MenuService{}.PowerTree)                           // 后台左侧菜单栏
		aApi.GET("/alist", handler.MenuService{}.AdminPowerList)                      // 后台菜单列表
		aApi.POST("/power/save", handler.MenuService{}.PowerPost)                     // 后台菜单列表
		aApi.GET("/book/list", handler.BookService{}.BookList)                        // 管理后台——文章列表
		aApi.POST("/book/cover_img/upload", handler.BookService{}.BookCoverImgUpload) // 管理后台——文章列表
		aApi.GET("/label", handler.LabelService{}.AdminLabelList)                     // 管理后台——标签列表
		aApi.GET("/label/switch", handler.LabelService{}.AdminLabelSwitch)            // 管理后台——修改字段值
		aApi.GET("/label/save", handler.LabelService{}.AdminLabelSave)                // 管理后台——添加/编辑
		aApi.GET("/set", handler.SetService{}.AdminSetList)                           // 管理后台——系统设置列表
		aApi.POST("/set/switch", handler.SetService{}.EditSet)                        // 管理后台——系统设置列表
		aApi.GET("/pwd_edit", handler.AdminService{}.AdminLoginPwdEdit)               // 管理后台——用户密码重置
		aApi.GET("/pvc", handler.PersonalResumeUrlService{}.AdminPrVisitList)         // 管理后台——简历访问连接列表
		aApi.GET("/pvl", handler.PageVisitLogService{}.AdminPvlList)                  // 管理后台——页面访问日志
		aApi.GET("/pvc/edit", handler.PersonalResumeUrlService{}.EditPvc)             // 管理后台——页面访问日志
		aApi.POST("/pvc/add", handler.PersonalResumeUrlService{}.AddPrUrl)            // 添加一个简历访问随机链接
	}

	// 前端接口路由组
	Api := r.Group("/api")
	{
		Api.GET("/labels", handler.LabelService{}.IndexLabel)             // 首页标签
		Api.GET("/book/list", handler.BookService{}.BookList)             // 首推荐文章列表
		Api.GET("/user/info", handler.AdminService{}.AdminInfo)           // 首推荐文章列表
		Api.GET("/myself/info", handler.AdminService{}.MySelfInfo)        // 首推荐文章列表
		Api.GET("/user/project", handler.AdminService{}.AdminUserProject) // 首推荐文章列表
		Api.GET("/com/list", handler.WorkExperienceService{}.List)        // 首页文章列表
	}

}
