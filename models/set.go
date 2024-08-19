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

func AdminSetList(limit, offset int, field string, filter map[string]interface{}) ([]*Set, int64, error) {
	var s []*Set
	var c int64
	l := db.Mysql.Model(&Set{})

	keyword, ok := filter["keyword"]
	if ok && keyword != "" {
		ids, err := db.SearchKeyword(keyword.(string), utils.ES_SET_INDEX)
		if err != nil {
			return nil, 0, err
		}
		l = l.Where("id in (?)", ids)
	}
	err := l.Count(&c).Error
	if limit > utils.NO_LIMIT && offset > utils.NO_OFFSET {
		err = l.Select(field).Order("created_at desc").Limit(limit).Offset(offset).Find(&s).Error
	} else {
		err = l.Select(field).Order("created_at desc").Find(&s).Error
	}
	if err != nil {
		return nil, 0, err
	}
	return s, c, nil
}

func (s *Set) GetById(key int64) (*Set, error) {
	data := new(Set)
	err := db.Mysql.Model(&Set{}).Where("id", key).Find(&data).Error
	if err != nil {
		return nil, err
	}
	return data, nil
}
func (s *Set) Update(id int64, updates map[string]interface{}) error {
	err := db.Mysql.Model(&Set{}).Where("id", id).Updates(updates).Error
	if err != nil {
		return err
	}
	return nil
}

func (s *Set) GetByKey(key string) (*Set, error) {
	data := new(Set)
	err := db.Mysql.Model(&Set{}).Where("key", key).Find(&data).Error
	if err != nil {
		return nil, err
	}
	return data, nil
}
