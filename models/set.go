package models

import (
	"blog_api/db"
	"blog_api/utils"
)

type Set struct {
	db.BaseModel
	Key    string `sql:"type:varchar(50)" gorm:"column(key)" json:"key"`
	Value  string `sql:"type:text" gorm:"column(value)" json:"value"`
	Status int    `sql:"tinyint(1)" gorm:"column(status)" json:"status" comment:"设置项是否有效：0-无效，1-有效"`
	Remark string `sql:"varchar(100)" gorm:"column(remark)" json:"remark"`
}

func AdminSetList(limit, offset int, field, keyword string) ([]Set, int64) {
	var s []Set
	var c int64
	l := db.Mysql.Model(&Set{})
	if keyword != "" {
		ids, err := db.SearchKeyword(keyword, utils.ES_SET_INDEX)
		if err != nil {
			return s, 0
		}
		l.Where("id in (?)", ids)
	}
	l.Count(&c)
	l.Select(field).Order("create_time desc").Limit(limit).Offset(offset).Scan(&s)
	return s, c
}

func (s *Set) Get(key string) (*Set, error) {
	data := new(Set)
	err := db.Mysql.Model(&Set{}).Where("key", key).Find(&data).Error
	if err != nil {
		return nil, err
	}
	return data, nil
}
