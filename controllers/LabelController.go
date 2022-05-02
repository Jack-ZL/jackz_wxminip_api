package controllers

import (
	"blog_api/models"
	"fmt"
	"github.com/gin-gonic/gin"
)

type LabelController struct {
	BaseController
}

func (l LabelController) IndexLabel(c *gin.Context) {
	where := fmt.Sprintf("is_show = 1 and is_del = 0")
	field := "id, label_name"
	llist := models.LabelList(where, field)
	l.success(c, "success", llist)
}
