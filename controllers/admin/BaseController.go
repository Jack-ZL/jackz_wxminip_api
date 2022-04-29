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
	Code    interface{} `json:"code"`
	Message interface{} `json:"message"`
	Data    interface{} `json:"data"`
}

func (b BaseController) success(c *gin.Context, api ...interface{}) {
	c.JSON(http.StatusOK, JsonRespones{
		Code:    api[0],
		Message: api[1],
		Data:    api[2],
	})
}

func (b BaseController) error(c *gin.Context, api ...interface{}) {
	c.JSON(http.StatusBadGateway, JsonRespones{
		Code:    api[0],
		Message: api[1],
		Data:    api[2],
	})
}
