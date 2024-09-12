package handler

import (
	"blog_api/params"
	"blog_api/store"
	"blog_api/utils"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/keemi-zhou/validation"
	"strconv"
	"strings"
	"time"
)

type LabelService struct {
	BaseService
}

/**
 * IndexLabel
 * @Description: 首页标签
 * @Author: Jazk-Z
 * @receiver l
 * @param c
 */
func (l LabelService) IndexLabel(c *gin.Context) {
	where := "is_show = 1 and is_del = 0"
	field := "id, label_name"
	llist := store.LabelList(where, field)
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
func (l LabelService) AdminLabelList(c *gin.Context) {
	filter, limit, offset, err := utils.GetFilterAndLimitOffset(c)
	if err != nil {
		l.error(c, "参数解析失败", err.Error())
		return
	}
	label := &store.Label{}
	llist, count, err := label.AdminLabelList(limit, offset, filter)
	if err != nil {
		l.error(c, "数据获取失败", err.Error())
		return
	}
	data := []*params.LabelItem{}
	for _, v := range llist {
		data = append(data, &params.LabelItem{
			CreatedAt: v.CreatedAt.Unix(),
			Id:        v.Id,
			IsShow:    v.IsShow,
			LabelName: v.LabelName,
			Order:     v.Order,
			UpdatedAt: v.UpdatedAt.Unix(),
		})
	}

	l.success(c, "success", params.LabelListResponse{
		Total: count,
		List:  data,
	})
	return
}

func (l LabelService) AdminLabelSwitch(c *gin.Context) {
	lid := strings.TrimSpace(c.DefaultQuery("lid", "0"))
	field := strings.TrimSpace(c.DefaultQuery("field", ""))
	value, _ := strconv.Atoi(c.DefaultQuery("value", "0"))
	valid := validation.Validation{}
	valid.Required(lid, "标签id")
	valid.Required(field, "标签字段名")
	if valid.HasErrors() {
		for _, err := range valid.Errors {
			l.error(c, err.Key, "")
			return
		}
	}

	where := fmt.Sprintf("id=%s", lid)
	data := map[string]interface{}{
		field: value,
	}
	err := store.AdminLabelUpdateField(where, data)
	if err != nil {
		l.error(c, err)
		return
	}
	l.success(c, "success", data)
	return
}

func (l LabelService) AdminLabelSave(c *gin.Context) {
	lid, _ := strconv.Atoi(c.DefaultQuery("id", "0"))
	label_name := strings.TrimSpace(c.DefaultQuery("label_name", ""))
	order, _ := strconv.Atoi(c.DefaultQuery("order", "0"))
	is_show, _ := strconv.Atoi(c.DefaultQuery("is_show", "0"))

	valid := validation.Validation{}
	valid.Required(label_name, "标签名不能为空")
	if valid.HasErrors() {
		for _, err := range valid.Errors {
			l.error(c, err.Key, "")
			return
		}
	}

	where := fmt.Sprintf("id = %v", lid)
	data := map[string]interface{}{
		"label_name": label_name,
		"order":      order,
		"is_show":    is_show,
	}
	if lid == 0 {
		data["add_time"] = time.Now().Unix()
	} else {
		data["update_time"] = time.Now().Unix()
	}
	err := store.AdminLabelCreateOrUpdate(lid, where, data)
	if err != nil {
		l.error(c, err, "")
	}
	l.success(c, "success", "")
}
