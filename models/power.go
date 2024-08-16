package models

import (
	"blog_api/db"
)

type Power struct {
	db.BaseModel
	Level    int    `sql:"type:tinyint(1)" gorm:"column(level)" json:"level"`
	ParentId int64  `sql:"type:int(10);default:0" gorm:"column(parent_id)" json:"parent_id"`
	Icon     string `sql:"type:varchar(50)" gorm:"column(icon)" json:"icon"`
	Name     string `sql:"type:varchar(50)" gorm:"column(name)" json:"name"`
	Path     string `sql:"type:varchar(50)" gorm:"column(path)" json:"path"`
	Desc     string `sql:"type:varchar(100)" gorm:"column(desc)" json:"desc"`
	Order    int    `sql:"type:tinyint(2);default:0" gorm:"column(order)" json:"order" comment:"排序：越小越靠前"`
	IsShow   int    `sql:"type:tinyint(1);default:0" gorm:"column(is_show)" json:"is_show" comment:"是否显示：0-不显示，1-显示"`
}

/**
 * PowerTree
 * @Description: 后台的左侧菜单tree
 * @Author: Jazk-Z
 * @return []map[string]interface{}
 */
func PowerTree() []map[string]interface{} {
	var pp []Power
	db.Mysql.Model(&Power{}).Where("is_show = ? and parent_id = ?", 1, 0).Order("`order`").Find(&pp)

	var cp []Power
	db.Mysql.Model(&Power{}).Where("is_show = ? and level = ?", 1, 2).Order("`order`").Find(&cp)

	var data []map[string]interface{}
	for _, v := range pp {
		item := make(map[string]interface{})
		item["id"] = v.Id
		item["level"] = v.Level
		item["icon"] = v.Icon
		item["name"] = v.Name
		item["path"] = v.Path
		var child []map[string]interface{}

		for _, vv := range cp {
			if vv.ParentId == v.Id {
				citem := make(map[string]interface{})
				citem["id"] = vv.Id
				citem["level"] = vv.Level
				citem["icon"] = vv.Icon
				citem["name"] = vv.Name
				citem["path"] = vv.Path
				child = append(child, citem)
			}
		}
		item["child"] = child

		data = append(data, item)
	}

	return data
}

func AdminPowerList(limit, offset int, keyword string) {

}
