package handler

import (
	"blog_api/params"
	"blog_api/store"
	"blog_api/utils"
	"fmt"
	"github.com/gin-gonic/gin"
)

type BookService struct {
	BaseService
}

func (a BookService) BookList(c *gin.Context) {
	filter, limit, offset, err := utils.GetFilterAndLimitOffset(c)
	if err != nil {
		a.error(c, "参数解析失败", err.Error())
		return
	}
	b := &store.Book{}
	list, cnt, err := b.List(limit, offset, filter)
	if err != nil {
		a.error(c, "数据获取失败", err.Error())
		return
	}
	data := []*params.BookItem{}
	for _, v := range list {
		data = append(data, v.ConvertToRsp())
	}

	resp := params.BookListResponse{
		List:  data,
		Total: cnt,
		Url:   "http://" + c.Request.Host + "/static",
	}
	a.success(c, "success", resp)
	return
}

func (a BookService) BookCoverImgUpload(c *gin.Context) {
	req := map[string]interface{}{}
	err := c.BindJSON(req)
	fmt.Println("req", req)
	if err != nil {
		fmt.Println("err", err)
		a.error(c, "数据获取失败", err.Error())
		return
	}
	a.error(c, "success", req)
	return
}
