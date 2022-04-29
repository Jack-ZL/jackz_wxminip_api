package main

import (
	"blog_api/routers"
	"fmt"
	"github.com/gin-gonic/gin"
)



func MiddleWare1(c *gin.Context) {
	fmt.Println("=====start-有名函数中间件11111=====")
	//c.Abort() //终止执行
	c.Next()
	fmt.Println("=====end-有名函数中间件11111=====")
}


func main() {
	// 创建一个默认的路由引擎
	r := gin.Default()
	/** 加载静态文件，
	param1：静态文件路由，可以自定义任意名字
	param2：静态文件实际的目录
	*/
	r.Static("/static", "/static")
	routers.ApiInit(r)

	// 启动一个web服务
	r.Run(":8800")

	// 自定义模板函数
	// TODO：注意，一定要放在加载模板之前去自定义模板函数
	//r.SetFuncMap(template.FuncMap{
	//	"ts2date": ts2date,
	//})
	//配置模板文件
	//r.LoadHTMLGlob("template/**/*")

	// 全局中间件
	//r.Use(MiddleWare1, MiddleWare2)

	//  配置路由
	//r.GET("/", func(req *gin.Context) {
	//	req.String(200, "message：%v", "hello，Gin")
	//})
	//
	//r.GET("/news", func(req *gin.Context) {
	//	req.String(200, "message：%v", "hello，Gin-news")
	//})
	//
	//r.POST("/add", func(req *gin.Context) {
	//	req.String(200, "message：%v", "Gin-post请求123123")
	//})
	//
	//r.PUT("/edit", func(req *gin.Context) {
	//	req.String(200, "message：%v", "Gin-put请求编辑数据")
	//})
	//
	//r.DELETE("/delete", func(req *gin.Context) {
	//	req.String(http.StatusOK, "message：%v", "Gin-delete请求删除数据")
	//})

	//r.GET("/", func(c *gin.Context) {
	//	c.String(200, "message:%v", "首页")
	//})
	//
	//r.GET("/json", func(c *gin.Context) {
	//	c.JSON(200, map[string]interface{}{
	//		"data": "json格式化返回数据",
	//		"msg":  "success",
	//	})
	//})
	//
	//r.GET("/json2", func(c *gin.Context) {
	//	c.JSON(200, gin.H{
	//		"data": "json2格式化返回数据",
	//		"msg":  "success",
	//	})
	//})
	//
	//r.GET("/json3", func(c *gin.Context) {
	//	a := &Json3{
	//		Title: "json3-结构体",
	//		Content:  "20000",
	//	}
	//	c.JSON(200, a)
	//})
	//
	//
	////jsonp返回数据：xxx({"title":"jsonp-结构体","code":20000});
	//r.GET("/jsonp", func(c *gin.Context) {
	//	a := &Json3{
	//		Title: "jsonp-结构体",
	//		Content:  "20000",
	//	}
	//	c.JSONP(200, a)
	//})
	//
	//r.GET("/xml", func(c *gin.Context) {
	//	a := &Json3{
	//		Title: "xml数据",
	//		Content:  "20000",
	//	}
	//	c.XML(http.StatusOK, a)
	//})
	//
	//r.GET("/news", func(c *gin.Context) {
	//	c.HTML(http.StatusOK, "news.html", gin.H{
	//		"page": "news",
	//	})
	//})
	//
	//r.GET("/goods", func(c *gin.Context) {
	//	c.HTML(http.StatusOK, "news.html", gin.H{
	//		"page": "goods页面",
	//		"price": 499,
	//	})
	//})
	//
	//r.GET("/art", func(c *gin.Context) {
	//	art := &Json3{
	//		Title: "文章标题",
	//		Content: "文章内容",
	//	}
	//	c.HTML(http.StatusOK, "news.html", gin.H{
	//		"page": "news页面",
	//		"art": art,
	//	})
	//})

	//r.GET("admin/news", func(c *gin.Context) {
	//	c.HTML(http.StatusOK, "admin/news.html", gin.H{
	//		"title": "admin的news页面",
	//		"content": "这是admin后台的news页面",
	//		"views": 1,
	//		"editors": []string{"Jack-Z", "Stark", "Foxs"},
	//		"hot": []interface{}{
	//			&HTML{
	//				Title: "热门推荐1",
	//				Content: "热门推荐1热门推荐1热门推荐1",
	//			},
	//			&HTML{
	//				Title: "热门推荐2",
	//				Content: "热门推荐2热门推荐2热门推荐2热门推荐2",
	//			},
	//		},
	//
	//		"recommend": []string{},
	//		"info": &ArtInfo{
	//			Time: "2022-04-04",
	//			Author: "王多余",
	//		},
	//		"time": 1650176383,
	//	})
	//})
	//
	//r.GET("/news", func(c *gin.Context) {
	//	c.HTML(http.StatusOK, "index/news.html", gin.H{
	//		"title": "index的news页面",
	//		"content": "这是用户看到的news页面",
	//	})
	//})

	////get请求传值
	//r.GET("/save", func(c *gin.Context) {
	//	name := c.Query("name")
	//	age := c.Query("age")
	//	score := c.DefaultQuery("score", "0")
	//
	//	c.JSON(http.StatusOK, gin.H{
	//		"name":  name,
	//		"age":   age,
	//		"score": score,
	//	})
	//})
	//
	//// post请求传值
	//r.POST("/edit", func(c *gin.Context) {
	//	id := c.DefaultPostForm("id", "0")
	//	title := c.PostForm("title")
	//	content := c.PostForm("content")
	//	c.JSON(http.StatusOK, gin.H{
	//		"文章id": id,
	//		"文章标题": title,
	//		"文章内容": content,
	//	})
	//})
	//
	//// post/get传值绑定到预定义的结构体
	//r.POST("/post", func(c *gin.Context) {
	//	pf := &PostForm{}
	//	err := c.ShouldBind(&pf)
	//	if err != nil {
	//		c.JSON(http.StatusBadRequest, gin.H{
	//			"msg": "参数错误",
	//		})
	//	} else {
	//		c.JSON(http.StatusOK, pf)
	//	}
	//
	//})
	//
	//// xml数据获取并解析
	//r.POST("/xml", func(c *gin.Context) {
	//	post_xml, _ := c.GetRawData() //获取c.Requset.Body请求数据
	//
	//	pf := &Xml{}
	//	err := xml.Unmarshal(post_xml, &pf)
	//	if err != nil {
	//		c.JSON(http.StatusBadRequest, gin.H{
	//			"msg": "参数错误",
	//		})
	//	} else {
	//		c.JSON(http.StatusOK, pf)
	//	}
	//
	//})
	//
	////动态路由：如/list/2322，即能获取搭配2322值
	//r.GET("/list/:page", func(c *gin.Context) {
	//	page := c.Param("page")
	//	c.JSON(http.StatusOK, gin.H{
	//		"当前页": page,
	//	})
	//})

	//r.GET("/middleware",
	//	func(c *gin.Context) {
	//		fmt.Println("I`m middleware")
	//		c.JSON(http.StatusOK, "中间件执行顺序")
	//	})
	//
	//r.GET("/noname_middleware", func(c *gin.Context) {
	//	fmt.Println("匿名函数中间件")
	//}, func(c *gin.Context) {
	//	fmt.Println("I`m middleware")
	//	c.JSON(http.StatusOK, "中间件执行顺序")
	//})

}



//func MiddleWare2(c *gin.Context) {
//	fmt.Println("=====start-有名函数中间件22222=====")
//
//	//c.Abort() //终止执行
//	c.Next()
//
//	fmt.Println("=====end-有名函数中间件22222=====")
//}

//type PostForm struct {
//	Id      string `json:"id" form:"id"`
//	Title   string `json:"title" form:"title"`
//	Content string `json:"content" form:"content"`
//}
//
//type Xml struct {
//	Id      string `json:"id" xml:"id"`
//	Title   string `json:"title" xml:"title"`
//	Content string `json:"content" xml:"content"`
//}
//
//type ArtInfo struct {
//	Time   string `json:"time"`
//	Author string `json:"author"`
//}

//func ts2date(timestamp int) string {
//	t := time.Unix(int64(timestamp), 0)
//	return t.Format("2006-01-02 15:04:05")
//}