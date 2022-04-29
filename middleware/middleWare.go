package middleware

import (
	"fmt"
	"github.com/gin-gonic/gin"
)

func Admin(c *gin.Context)  {
	fmt.Println("admin中间件")
	//c.Set("mw", "中间件设置的数据")
	//
	//fmt.Println("当前路由：",c.Request.URL)
}