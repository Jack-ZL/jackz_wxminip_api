package controllers

import (
	"blog_api/models"
	"github.com/gin-gonic/gin"
)

type PowerController struct {
	BaseController
}

func (u PowerController) PowerList(c *gin.Context) {
	ptree := models.PowerTree()
	u.success(c, "success", ptree)
	return
}
