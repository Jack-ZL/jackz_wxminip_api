package controllers

import (
	"blog_api/models"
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
func (u PowerController) PowerList(c *gin.Context) {
	ptree := models.PowerTree()
	u.success(c, "success", ptree)
	return
}
