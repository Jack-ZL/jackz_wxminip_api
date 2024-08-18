package controllers

import (
	"blog_api/models"
	"github.com/gin-gonic/gin"
	"strconv"
	"strings"
)

type SetController struct {
	BaseController
}

/*
设置项列表
*/
func (s SetController) AdminSetList(c *gin.Context) {
	keyword := strings.TrimSpace(c.DefaultQuery("keyword", ""))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "13"))

	offset := (page - 1) * limit
	list, total := models.AdminSetList(limit, offset, "*", keyword)
	data := make(map[string]interface{})
	data["list"] = list
	data["total"] = total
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
	data, err := st.Get(key)
	if err != nil {
		s.error(c, "error", err.Error())
	}
	s.success(c, "success", data)
	return
}
