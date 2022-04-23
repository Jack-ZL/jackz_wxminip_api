package index

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

type IndexController struct {

}


/**
 * Index
 * Author: Jazk-Z
 * @Description:
 * @receiver u
 * @param c
 */
func (u IndexController) Index(c *gin.Context) {
	c.String(http.StatusOK, "--------前台首页接口-----------")
}
