package controllers

import (
	"blog_api/models"
	"github.com/gin-gonic/gin"
	"strconv"
)

type CategoryController struct {
	BaseController
}


/**
 * IndexCatTree
 * @Description: 首页栏目分类树
 * @Author: Jazk-Z
 * @receiver cc
 * @param c
 */
func (cc CategoryController) IndexCatTree(c *gin.Context) {
	cat_info := models.CategoryTree()
	cc.success(c, "success", cat_info)
	return
}

/**
 * IndexCatBreadcrumb
 * @Description: 首页面包屑
 * @Author: Jazk-Z
 * @receiver cc
 * @param c
 */
func (cc CategoryController) IndexCatBreadcrumb(c *gin.Context) {
	cat_id, _ := strconv.Atoi(c.DefaultQuery("cat", "0"))

	cb := models.CatBreadcrumb(cat_id)
	cc.success(c, "success", cb)
	return
}
