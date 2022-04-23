package admin

import (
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
	//c.String(http.StatusOK, "admin登录接口-----------")
	u.success(c)
}
