package models

import (
	"blog_api/db"
)

type Label struct {
	Id         int    `gorm:"column(id)" json:"id"`
	LabelName  string `gorm:"column(label_name)" json:"label_name"`
	Order      int    `gorm:"column(order)" json:"order"`
	IsShow     int    `gorm:"column(is_show)" json:"is_show"`
	IsDel      int    `gorm:"column(is_del)" json:"is_del"`
	AddTime    uint64 `gorm:"column(add_time)" json:"add_time"`
	UpdateTime uint64 `gorm:"column(update_time)" json:"update_time"`
}

func (*Label) TableName() string {
	return "blog_label"
}

type Ll struct {
	Id        int    `gorm:"column(id)" json:"id"`
	LabelName string `gorm:"column(label_name)" json:"label_name"`
}

/**
 * LabelList
 * @Description: 首页标签
 * @Author: Jazk-Z
 * @param where
 * @param field
 * @return []Ll
 */
func LabelList(where, field string) []Ll {
	var a []Ll
	db.Mysql.Model(&Label{}).Where(where).Select(field).Scan(&a)
	return a
}
