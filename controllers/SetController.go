package controllers

import (
	"blog_api/models"
	"blog_api/params"
	"blog_api/utils"
	"github.com/gin-gonic/gin"
	"strings"
)

type SetController struct {
	BaseController
}

/*
设置项列表
*/
func (s SetController) AdminSetList(c *gin.Context) {
	filter, limit, offset, err := utils.GetFilterAndLimitOffset(c)
	if err != nil {
		s.error(c, "get setList error")
		return
	}

	list, total, err := models.AdminSetList(limit, offset, "*", filter)
	if err != nil {
		s.error(c, "get setList error")
		return
	}

	setList := []*params.Set{}
	for _, v := range list {
		setList = append(setList, &params.Set{
			Id:        v.Id,
			CreatedAt: v.CreatedAt.Unix(),
			UpdatedAt: v.UpdatedAt.Unix(),
			Key:       v.Key,
			Value:     v.Value,
			Status:    v.Status,
			Remark:    v.Remark,
		})
	}

	data := &params.SetListResponse{
		List:  setList,
		Total: total,
	}
	s.success(c, "success", data)
	return
}

/*
根据key获取设置
*/
func (s SetController) Get(c *gin.Context) {
	key := strings.TrimSpace(c.DefaultQuery("key", ""))
	if key == "" {
		s.error(c, "query empty", "参数为空")
		return
	}
	st := &models.Set{}
	data, err := st.GetByKey(key)
	if err != nil {
		s.error(c, "error", err.Error())
	}
	s.success(c, "success", data)
	return
}

func (s SetController) EditSet(c *gin.Context) {
	req := &params.SetEditRequest{}
	err := c.BindJSON(req)
	if err != nil {
		s.error(c, "params get error", err.Error())
		return
	}
	st := &models.Set{}
	data, err := st.GetById(req.Id)
	if err != nil {
		s.error(c, "get set error", err.Error())
		return
	}

	if data.Id == 0 {
		s.error(c, "set not existence", err.Error())
		return
	}

	if len(req.Updates) > 0 {
		updates := map[string]interface{}{}
		for _, field := range req.Updates {
			switch field {
			case "status":
				updates["status"] = req.Status
			case "key":
				updates["key"] = req.Key
			case "value":
				updates["value"] = req.Value
			case "remark":
				updates["remark"] = req.Remark
			default:

			}
		}
		err := st.Update(req.Id, updates)
		if err != nil {
			s.error(c, "set update error", err.Error())
			return
		}
		s.success(c, "success", "")
		return
	}

	s.success(c, "暂无可更新项", "")
	return
}
