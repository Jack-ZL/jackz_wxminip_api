package models

import (
	"blog_api/db"
	"time"
)

type Power struct {
	db.BaseModel
	Level    int    `sql:"type:tinyint(1)" gorm:"column(level)" json:"level"`
	ParentId int64  `sql:"type:bigint(20);default:0" gorm:"column(parent_id)" json:"parent_id"`
	Icon     string `sql:"type:varchar(50)" gorm:"column(icon)" json:"icon"`
	Name     string `sql:"type:varchar(50)" gorm:"column(name)" json:"name"`
	Path     string `sql:"type:varchar(50)" gorm:"column(path)" json:"path"`
	Desc     string `sql:"type:varchar(100)" gorm:"column(desc)" json:"desc"`
	Order    int    `sql:"type:tinyint(2);default:0" gorm:"column(order)" json:"order" comment:"排序：越小越靠前"`
	IsShow   int    `sql:"type:tinyint(1);default:0" gorm:"column(is_show)" json:"is_show" comment:"是否显示：0-不显示，1-显示"`
}

type PowerTree struct {
	Id        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	Level     int       `json:"level"`
	ParentId  int64     `json:"parent_id"`
	Icon      string    `json:"icon"`
	Name      string    `json:"name"`
	Path      string    `json:"path"`
	Desc      string    `json:"desc"`
	Order     int       `json:"order"`
	IsShow    int       `json:"is_show"`
	Children  []*PowerTree
}

/*
菜单列表
*/
func (p *Power) AdminPowerList(limit, offset int, filter map[string]interface{}) ([]*PowerTree, int64, error) {
	dbCli := db.Mysql.Model(&Power{}).Where("is_show", 1)
	var pp []*PowerTree
	var count int64

	keyWord, ok := filter["keyword"]
	if ok && keyWord != "" {
		dbCli = dbCli.Where("name like ?", "%"+keyWord.(string)+"%")
	}
	err := dbCli.Count(&count).Error

	if limit > 0 && offset > 0 {
		err = dbCli.Order("order").Offset(offset).Limit(limit).Find(&pp).Error
	} else {
		err = dbCli.Order("order").Find(&pp).Error
	}

	if err != nil {
		return nil, 0, err
	}
	return pp, count, nil
}
