package admin

import (
	"blog_api/db"
	"blog_api/models"
	"blog_api/utils"
	"fmt"
	"github.com/gin-gonic/gin"
	"strings"
	"time"
)

type AdminController struct {
	BaseController
}

/**
 * AdminUserLogin
 * Author: Jazk-Z
 * @Description: 后台登录接口
 * @param c
 */
func (u AdminController) AdminUserLogin(c *gin.Context) {
	username := strings.TrimSpace(c.Query("username"))
	password := strings.TrimSpace(c.Query("password"))

	where := fmt.Sprintf("username = '%s'", username)
	auinfo, row := models.AdminUserInfo(where)
	if row == 0 {
		u.error(c, "该用户不存在", "")
		return
	}

	pwdtmp := utils.DoubleStrMerge(password, auinfo.Salt)
	passwordEncrypt := utils.Md5Encrypt(pwdtmp)
	if passwordEncrypt == auinfo.Password {
		token := utils.Md5Encrypt(fmt.Sprintf("%v%v", auinfo.Id, time.Now().Unix()))
		db.RedisSetInt(token, int(auinfo.Id), models.TOKEN_VALID_TIME)
		u.success(c, "登录成功", gin.H{
			"au":    auinfo.Username,
			"token": token,
			"id":    auinfo.Id,
		})
		return
	}
	u.error(c, "用户名或密码错误", "")
	return
}

/**
 * AdminDataPanel
 * @Description: 后台首页数据面板
 * @Author: Jazk-Z
 * @receiver u
 * @param c
 */
func (u AdminController) AdminDataPanel(c *gin.Context) {
	data_panel := map[string]interface{}{
		"art_count":     models.ArtCount(),
		"date":          time.Now().Format("2006-01-02"),
		"php":           "7.3.28（NTS）",
		"sql":           "MySQL-5.7.34",
		"server":        "Nginx-1.18.0",
		"system":        "CentOS Linux release 7.7.1908 (Core)",
		"redis":         "6.2.6",
		"vue":           "2.5.2",
		"iview":         "4.0.0",
		"elasticsearch": "7.16.3-linux-x86_64",
	}
	u.success(c, "success", data_panel)
	return
}


/**
 * AdminLogout
 * @Description: 后台退出登录
 * @Author: Jazk-Z
 * @receiver u
 * @param c
 */
func (u AdminController) AdminLogout(c *gin.Context) {
	c.Set("auid", 0)
	u.success(c, "success_logout", "")
}
