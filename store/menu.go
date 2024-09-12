package store

import (
	"blog_api/db"
)

type Menu struct {
	db.BaseModel
	Level    int    `gorm:"type:tinyint(1);not null;default:1" json:"level"`
	ParentId int64  `gorm:"type:int(10);not null;default:0" json:"parent_id"`
	Icon     string `gorm:"type:varchar(50);not null;default:''" json:"icon"`
	Name     string `gorm:"type:varchar(50);not null;default:''" json:"name"`
	Path     string `gorm:"type:varchar(50);not null;default:''" json:"path"`
	Desc     string `gorm:"type:varchar(100);not null;default:''" json:"desc"`
	Order    int    `gorm:"type:tinyint(3);not null;default:0" json:"order" comment:"排序：越小越靠前"`
	IsShow   int    `gorm:"type:tinyint(1);not null;default:0" json:"is_show" comment:"是否显示：0-不显示，1-显示"`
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
