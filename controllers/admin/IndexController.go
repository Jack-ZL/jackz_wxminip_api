package admin

import (
	"fmt"
	"github.com/gin-gonic/gin"
)

type IndexController struct {
	BaseController
}

func (u IndexController) AdminIndex(c *gin.Context) {
	mw, _ := c.Get("mw")
	fmt.Println("get_middlewa_value：", mw)

	date := "1651234566"

	c.String(200, date)
	//u.error(c)
}
