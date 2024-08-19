package controllers

import (
	"blog_api/models"
	"blog_api/params"
	"blog_api/utils"
	"github.com/gin-gonic/gin"
)

type PageVisitLogController struct {
	BaseController
}

/**
 * AdminPrVisitList
 * @Description: 管理后台——页面访问日志
 * @Author: Jazk-Z
 * @receiver l
 * @param c
 */
func (l PageVisitLogController) AdminPvlList(c *gin.Context) {
	filter, limit, offset, err := utils.GetFilterAndLimitOffset(c)
	if err != nil {
		l.error(c, "参数解析错误")
		return
	}

	list, total, err := models.AdminPvl(limit, offset, "*", filter)
	if err != nil {
		l.error(c, "数据获取失败")
		return
	}

	data := []*params.PageVisitLog{}
	for _, v := range list {
		data = append(data, &params.PageVisitLog{
			Id:         v.Id,
			CreatedAt:  v.CreatedAt.Unix(),
			UpdatedAt:  v.UpdatedAt.Unix(),
			Ip:         v.Ip,
			Ip2int:     v.Ip2int,
			Location:   v.Location,
			Client:     v.Client,
			VisitTimes: v.VisitTimes,
			Page:       v.Page,
			Log:        v.Log,
			LatelyTime: v.LatelyTime.Unix(),
		})
	}

	rsp := &params.PageVisitLOgListResponse{
		List:  data,
		Total: total,
	}
	l.success(c, "success", rsp)
	return
}
