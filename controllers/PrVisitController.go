package controllers

import (
	"blog_api/db"
	"blog_api/models"
	"blog_api/params"
	"blog_api/utils"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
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
	filter, limit, offset, err := utils.GetFilterAndLimitOffset(c)
	if err != nil {
		l.error(c, "get PrVisitList error")
		return
	}

	list, total := models.AdminPrVisit(limit, offset, "*", filter)

	data := []*params.PrVisitControl{}
	for _, v := range list {
		data = append(data, &params.PrVisitControl{
			Id:        v.Id,
			CreatedAt: v.CreatedAt.Unix(),
			UpdatedAt: v.UpdatedAt.Unix(),
			RandStr:   v.RandStr,
			ValidTime: v.ValidTime.Unix(),
		})
	}
	rsp := &params.PrVisitControlListResponse{
		List:  data,
		Total: total,
	}
	l.success(c, "success", rsp)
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
func (p PrVisitController) AddPrUrl(c *gin.Context) {
	req := params.AddPvcRequest{}
	err := c.BindJSON(&req)
	if err != nil {
		p.error(c, "参数解析失败", err.Error())
		return
	}
	pvc := &models.PrVisitControl{
		BaseModel: db.BaseModel{
			Id: utils.NextId(),
		},
		RandStr: utils.GetRandomString(8),
	}
	if req.ValidDay > 0 {
		pvc.ValidTime = time.Now().AddDate(0, 0, req.ValidDay)
	} else {
		pvc.ValidTime = time.Now().Add(2 * time.Hour)
	}
	err = pvc.AddPrVisitControl()
	if err != nil {
		p.error(c, "create pvc url error", err.Error())
		return
	}
	p.success(c, "success", "")
	return
}

func (p PrVisitController) EditPvc(c *gin.Context) {
	id := strings.TrimSpace(c.DefaultQuery("id", ""))
	if id == "" {
		p.error(c, "参数为空")
		return
	}

	pvc := &models.PrVisitControl{}
	err := pvc.Update(id)
	if err != nil {
		p.error(c, err.Error())
		return
	}
	p.success(c, "success", "")
	return
}
