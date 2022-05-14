package controllers

import (
	"blog_api/models"
	"github.com/gin-gonic/gin"
	"strconv"
	"strings"
)

type PrVisitController struct {
	BaseController
}

/**
 * AdminPrVisitList
 * @Description: 管理后台——简历访问
 * @Author: Jazk-Z
 * @receiver l
 * @param c
 */
func (l PrVisitController) AdminPrVisitList(c *gin.Context) {
	keyword := strings.TrimSpace(c.DefaultQuery("keyword", ""))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset := (page - 1) * limit

	list, total := models.AdminPrVisit(limit, offset, "*", keyword)
	data := make(map[string]interface{})
	data["list"] = list
	data["total"] = total
	l.success(c, "success", data)
	return
}
