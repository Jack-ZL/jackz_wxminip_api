package controllers

import (
	"blog_api/models"
	"fmt"
	"github.com/gin-gonic/gin"
	"strconv"
	"strings"
)

type LabelController struct {
	BaseController
}

/**
 * IndexLabel
 * @Description: 首页标签
 * @Author: Jazk-Z
 * @receiver l
 * @param c
 */
func (l LabelController) IndexLabel(c *gin.Context) {
	where := fmt.Sprintf("is_show = 1 and is_del = 0")
	field := "id, label_name"
	llist := models.LabelList(where, field)
	l.success(c, "success", llist)
	return
}

/**
 * AdminLabelList
 * @Description: 管理后台——标签列表
 * @Author: Jazk-Z
 * @receiver l
 * @param c
 */
func (l LabelController) AdminLabelList(c *gin.Context) {
	keyword := strings.TrimSpace(c.DefaultQuery("keyword", ""))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset := (page - 1) * limit

	llist, count := models.AdminLabelList(limit, offset, "*", keyword)
	data := make(map[string]interface{})
	data["list"] = llist
	data["count"] = count
	l.success(c, "success", data)
	return
}
