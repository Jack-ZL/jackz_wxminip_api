package admin

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

type BaseController struct {
}

/**
 * @Description: 接口返回数据结构定义
 */
type JsonRespones struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func (b BaseController) success(c *gin.Context) {
	c.SetCookie(
		"gin-cookie", //cookie的key
		"cookie",     //cookie的value值
		3600,         //过期时间
		"/",          //cookie的路径
		"localhost",  //cookie的路径的作用域，本地调试配置为localhost，正式上线配置为线上域名
		false,        //当secure为true时，cookie在http中无效，只有在https中才有效
		true) // httpOnly是微软对cookie做的扩展，如果在这里设置”httpOnly“属性，则通过程序（JS脚本、applet等）将无法读取到cookie信息，防止XSS攻击
	c.String(http.StatusOK, "成功")
}

func (b BaseController) error(c *gin.Context) {
	c.String(http.StatusBadGateway, "失败")
}
