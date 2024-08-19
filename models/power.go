package models

import (
	"blog_api/db"
)

type Menu struct {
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
	*Menu
	Children []*PowerTree `json:"children"`
}

/*
菜单列表
*/
func (p *Menu) AdminPowerList(limit, offset int, filter map[string]interface{}) ([]*Menu, int64, error) {
	dbCli := db.Mysql.Model(&Menu{}).Where("is_show", 1)
	var pp []*Menu
	var count int64

	keyWord, ok := filter["keyword"]
	if ok && keyWord != "" {
		dbCli = dbCli.Where("name like ?", "%"+keyWord.(string)+"%")
	}
	level, ok := filter["level"]
	if ok {
		dbCli = dbCli.Where("level", level)
	}

	err := dbCli.Count(&count).Error

	if limit > 0 && offset > 0 {
		err = dbCli.Order("`order`").Offset(offset).Limit(limit).Scan(&pp).Error
	} else {
		err = dbCli.Order("`order`").Scan(&pp).Error
	}

	if err != nil {
		return nil, 0, err
	}
	return pp, count, nil
}

func (m *Menu) Create() error {
	err := db.Mysql.Model(&Menu{}).Create(m).Error
	return err
}

func (m *Menu) Update(updates map[string]interface{}) error {
	err := db.Mysql.Model(&Menu{}).Where("id", m.Id).Updates(updates).Error
	return err
}
