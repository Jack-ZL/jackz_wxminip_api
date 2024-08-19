package controllers

import (
	"blog_api/models"
	"blog_api/params"
	"blog_api/utils"
	"github.com/gin-gonic/gin"
	"strconv"
)

type PowerController struct {
	BaseController
}

/**
 * PowerList
 * @Description: 后台的左侧菜单tree
 */
func (p PowerController) PowerTree(c *gin.Context) {
	ptree := models.Menu{}

	pList, _, err := ptree.AdminPowerList(utils.NO_OFFSET, utils.NO_LIMIT, map[string]interface{}{})
	if err != nil {
		p.error(c, "菜单获取失败", err.Error())
		return
	}
	pTree := []*params.PowerTree{}
	for _, v := range pList {
		pTree = append(pTree, &params.PowerTree{
			Id:        v.Id,
			CreatedAt: v.CreatedAt.Unix(),
			UpdatedAt: v.UpdatedAt.Unix(),
			Level:     v.Level,
			ParentId:  v.ParentId,
			Icon:      v.Icon,
			Name:      v.Name,
			Path:      v.Path,
			Desc:      v.Desc,
			Order:     v.Order,
			IsShow:    v.IsShow,
			Children:  nil,
		})
	}

	tree := formatPowerTree(pTree, int64(0))
	p.success(c, "success", tree)
	return
}

func formatPowerTree(categories []*params.PowerTree, parentId int64) []*params.PowerTree {
	result := []*params.PowerTree{}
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

	power := &models.Menu{}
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

func (p PowerController) PowerPost(c *gin.Context) {
	req := &params.PowerPostRequest{}
	c.BindJSON(&req)
	var err error
	m := &models.Menu{}
	if req.Id == 0 { //添加操作
		m.Id = utils.NextId()
		m.Desc = req.Desc
		m.Icon = req.Icon
		m.IsShow = req.IsShow
		m.Level, _ = strconv.Atoi(req.Level)
		m.Name = req.Name
		m.ParentId = req.ParentId
		m.Path = req.Path
		err = m.Create()
	} else {
		updates := utils.Struct2Map(req)
		m.Id = req.Id
		err = m.Update(updates)
	}

	if err != nil {
		p.error(c, "菜单提交保存失败", "menu post error")
		return
	}
	p.success(c, "success")
	return
}
