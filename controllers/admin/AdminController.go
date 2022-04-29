package admin

import (
	"blog_api/db"
	"blog_api/models"
	"fmt"
	"github.com/gin-gonic/gin"
)

type UserController struct {
	BaseController
}

/**
 * AdminUserLogin
 * Author: Jazk-Z
 * @Description: 后台登录接口
 * @param c
 */
func (u UserController) AdminUserLogin(c *gin.Context) {
	aid := c.Query("id")
	where := fmt.Sprintf("id = %v", aid)
	auinfo := models.AdminUserInfo(where)

	db.RedisSetStr("admin", auinfo.Username, 1000)

	u.success(c, 0, "success", auinfo)
}
