package controllers

import (
	"blog_api/db"
	"blog_api/models"
	"blog_api/params"
	"blog_api/utils"
	"encoding/json"
	"fmt"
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

/*
链接有效性校验
*/
func (p PrVisitController) PvcCheck(c *gin.Context) {
	res := &params.PvcCheckReq{}
	err := c.BindJSON(res)
	if err != nil {
		p.error(c, "post params get error", err.Error())
		return
	}
	fmt.Println(res)
	resJson, _ := json.Marshal(res)
	client := c.Request.Header.Get("User-Agent")
	ip2int, err := utils.Ip2Long(res.Ip)
	if err != nil {
		p.error(c, "ip 2 int error", err.Error())
		return
	}
	log := &models.PageVisitLog{
		BaseModel: db.BaseModel{
			Id: utils.NextId(),
		},
		Ip:         res.Ip,
		Ip2int:     ip2int,
		Location:   res.Location,
		Client:     client,
		VisitTimes: 1,
		Page:       "/pr",
		LatelyTime: time.Now(),
	}

	if res.T == "" {
		err := log.Create()
		if err != nil {
			p.error(c, "success", "PageVisitLog error", "t 参数为空")
			return
		}
	}
	log.Log = string(resJson)

	pvc := &models.PrVisitControl{RandStr: res.T}
	check, err := pvc.PrValidTimeCheck(log)
	if err != nil {
		p.error(c, "链接校验失败", err.Error())
		return
	}
	if check {
		p.success(c, "success", "")
		return
	}

	p.error(c, "链接已经失效", "The link has expired")
	return
}

/*
生成一个随机链接
*/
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
	pvc := &models.PrVisitControl{
		RandStr:   randStr,
		ValidTime: validTime,
	}
	err := pvc.AddPrVisitControl()
	if err != nil {
		p.error(c, "create error", err.Error())
		return
	}
	p.success(c, "success", "")
	return
}
