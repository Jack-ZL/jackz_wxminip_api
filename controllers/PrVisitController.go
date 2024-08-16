package controllers

import (
	"blog_api/models"
	"blog_api/utils"
	"github.com/gin-gonic/gin"
	"strconv"
	"strings"
	"time"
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

func (p PrVisitController) PvcCheck(c *gin.Context) {

}

func (p PrVisitController) Make(c *gin.Context) {
	randStr := c.PostForm("rand_str")
	validTimeStr := c.PostForm("valid_time")

	if randStr == "" {
		randStr = utils.GetRandomString(8)
	}

	validTime := time.Now().Add(2 * time.Hour)
	if validTimeStr != "" {
		validTimeInt, _ := strconv.ParseInt(validTimeStr, 10, 64)
		validTime = time.Unix(validTimeInt, 0)
	}

	err := models.AddPrVisitControl(models.PrVisitControl{
		RandStr:   randStr,
		ValidTime: validTime,
	})
	if err != nil {
		p.error(c, "create error", err.Error())
		return
	}
	p.success(c, "success", "")
	return
}
