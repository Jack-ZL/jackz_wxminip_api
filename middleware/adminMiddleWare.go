package middleware

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"time"
)

func Admin(c *gin.Context)  {
	fmt.Println("当前时间：", time.Now())
	c.Set("mw", "中间件设置的数据")

	fmt.Println("当前路由：",c.Request.URL)
}