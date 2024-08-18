package controllers

import (
	"blog_api/db"
	"blog_api/models"
	"blog_api/params"
	"blog_api/utils"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/keemi-zhou/validation"
	"strings"
	"time"
)

type ArticleController struct {
	BaseController
}

/**
 * IndexHotArticleList
 * @Description: 获取推荐列表
 * @Author: Jazk-Z
 * @receiver a
 * @param c
 */
func (a ArticleController) IndexHotArticleList(c *gin.Context) {
	limit := c.DefaultQuery("limit", "7")
	res := models.HotArticleList(limit)
	a.success(c, "success", res)
	return
}

/**
 * IndexArticleListByCat
 * @Description: 首页文章列表
 * @Author: Jazk-Z
 * @receiver a
 * @param c
 */
func (a ArticleController) IndexArticleListByCat(c *gin.Context) {
	filter, limit, offset, err := utils.GetFilterAndLimitOffset(c)
	if err != nil {
		a.error(c, "参数解析失败", err.Error())
	}
	filter["action_type"] = 0
	list, total := models.ArticleListByCat(limit, offset, filter)
	resp := params.ArticleListResponse{
		List:  list,
		Total: total,
		Url:   "http://" + c.Request.Host + "/static",
	}
	a.success(c, "success", resp)
	return
}

/**
 * IndexArticleClick
 * @Description: 点击文章去详情页
 * @Author: Jazk-Z
 * @receiver a
 * @param c
 */
func (a ArticleController) IndexArticleClick(c *gin.Context) {
	art_id := c.Query("art_id")
	ip := strings.TrimSpace(c.DefaultQuery("ip", ""))
	location := strings.TrimSpace(c.DefaultQuery("location", ""))

	valid := validation.Validation{}
	valid.Required(art_id, "文章id丢了")
	if valid.HasErrors() {
		for _, err := range valid.Errors {
			a.error(c, err.Key, "")
			return
		}
	}

	ip2int, _ := utils.Ip2Long(ip)

	var pvl = models.PageVisitLog{
		Ip:       ip,
		Ip2int:   ip2int,
		Location: location,
		Client:   c.Request.UserAgent(),
		BaseModel: db.BaseModel{
			CreatedAt: time.Now(),
		},
		VisitTimes: 1,
		Page:       fmt.Sprintf("/Details?id=%v", art_id),
		Log:        fmt.Sprintf("%vid为：%v", models.CODE2ERROR[1002], art_id),
		LatelyTime: time.Now(),
	}

	res := models.AddPageVisitLog(pvl, art_id, 1)
	a.success(c, "success", res)
	return
}

/**
 * IndexArticleDetail
 * @Description: 通过id获取文章详情
 * @Author: Jazk-Z
 * @receiver a
 * @param c
 */
func (a ArticleController) IndexArticleDetail(c *gin.Context) {
	art_id := c.Query("id")
	valid := validation.Validation{}
	valid.Required(art_id, "文章id丢了")
	if valid.HasErrors() {
		for _, err := range valid.Errors {
			a.error(c, err.Key, "")
			return
		}
	}

	ad, ct := models.ArticleDetailById(art_id)
	if ct != nil {
		a.error(c, "文章不存在", "")
		return
	}
	a.success(c, "success", ad)
	return
}

/**
 * AdminArticleList
 * @Description: 管理后台——文章列表
 * @Author: Jazk-Z
 * @receiver a
 * @param c
 */
func (a ArticleController) AdminArticleList(c *gin.Context) {
	filter, limit, offset, err := utils.GetFilterAndLimitOffset(c)
	if err != nil {
		a.error(c, "参数解析失败", err.Error())
	}
	list, total := models.ArticleListByCat(limit, offset, filter)

	resp := params.ArticleListResponse{
		List:  list,
		Total: total,
		Url:   "http://" + c.Request.Host + "/static",
	}
	a.success(c, "success", resp)
	return
}
