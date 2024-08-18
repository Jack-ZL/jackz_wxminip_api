package controllers

import (
	"blog_api/models"
	"blog_api/params"
	"blog_api/utils"
	"github.com/gin-gonic/gin"
)

type PowerController struct {
	BaseController
}

/**
 * PowerList
 * @Description: 后台的左侧菜单tree
 * @Author: Jazk-Z
 * @receiver u
 * @param c
 */
func (p PowerController) PowerTree(c *gin.Context) {
	ptree := models.Power{}

	pTree, _, err := ptree.AdminPowerList(utils.NO_OFFSET, utils.NO_LIMIT, map[string]interface{}{})
	if err != nil {
		p.error(c, "菜单获取失败", err.Error())
	}

	tree := formatPowerTree(pTree, int64(0))
	p.success(c, "success", tree)
	return
}

func formatPowerTree(categories []*models.PowerTree, parentId int64) []*models.PowerTree {
	result := []*models.PowerTree{}
	for _, category := range categories {
		if category.ParentId == parentId {
			children := formatPowerTree(categories, category.Id)
			category.Children = children
			result = append(result, category)
		}
	}
	return result
}

/*
获取菜单列表
*/
func (p PowerController) AdminPowerList(c *gin.Context) {
	filter, limit, offset, err := utils.GetFilterAndLimitOffset(c)
	if err != nil {
		p.error(c, "参数解析错误", "")
		return
	}

	power := &models.Power{}
	list, cnt, err := power.AdminPowerList(limit, offset, filter)
	if err != nil {
		p.error(c, "菜单列表获取失败", "menu list get error")
		return
	}
	resp := params.PowerListResponse{
		List:  list,
		Total: cnt,
		Url:   "",
	}
	p.success(c, "success", resp)
	return
}
