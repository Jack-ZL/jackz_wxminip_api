package controllers

import (
	"blog_api/models"
	"github.com/gin-gonic/gin"
	"strconv"
)

type CategoryController struct {
	BaseController
}

func (cc CategoryController) IndexCatTree(c *gin.Context) {
	cat_info := models.CategoryTree()
	cc.success(c, "success", cat_info)
}

func (cc CategoryController) IndexCatBreadcrumb(c *gin.Context) {
	cat_id, _ := strconv.Atoi(c.DefaultQuery("cat", "0"))

	cb := models.CatBreadcrumb(cat_id)
	cc.success(c, "success", cb)
}