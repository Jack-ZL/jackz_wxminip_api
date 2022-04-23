package admin

import (
	"blog_api/models"
	"fmt"
	"github.com/gin-gonic/gin"
)

type IndexController struct {
	BaseController
}

func (u IndexController) AdminIndex(c *gin.Context) {
	mw, _ := c.Get("mw")
	fmt.Println("get_middlewa_value：", mw)

	v, _ := mw.(string) //类型断言

	date := models.Time2Date(1651234566)

	c.String(200, v+date)
	//u.error(c)
}
