package main

import (
	"blog_api/routers"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
)

func main() {
	// 创建一个默认的路由引擎
	r := gin.Default()
	/** 加载静态文件，
	param1：静态文件路由，可以自定义任意名字
	param2：静态文件实际的目录
	*/
	r.StaticFS("/static", http.Dir("./static"))
	routers.ApiInit(r)

	fmt.Println("小程序接口服务启动")

	// 启动一个web服务（端口可以自定义）
	r.Run("0.0.0.0:8082")
}
