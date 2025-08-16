package store

import (
	"blog_api/db"
	"blog_api/utils"
	"errors"
	"fmt"
)

type Label struct {
	db.BaseModel
	LabelName string `gorm:"type:varchar(100);not null;default:''" json:"label_name"`
	Order     int    `gorm:"type:tinyint(3);not null;default:0" json:"order" comment:"排序：越小越靠前"`
	IsShow    int    `gorm:"type:tinyint(1);not null;default:0" json:"is_show" comment:"是否显示：0-不显示，1-显示"`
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

func (l *Label) AdminLabelList(limit, offset int, filter map[string]interface{}) ([]*Label, int64, error) {
	var a []*Label
	var c int64
	sel := db.Mysql.Model(&Label{})
	for k, v := range filter {
		if k == "keyword" {
			if v.(string) != "" {
				sel = sel.Where("label_name like ?", "%"+v.(string)+"%")
			}
			continue
		} else {
			sel = sel.Where(fmt.Sprintf("%v = `%v`", k, v))
		}
	}

	err := sel.Count(&c).Error
	if limit != utils.NO_LIMIT && offset != utils.NO_OFFSET {
		err = sel.Order("created_at desc").Limit(limit).Offset(offset).Find(&a).Error
	} else {
		err = sel.Order("created_at desc").Find(&a).Error
	}
	if err != nil {
		return nil, 0, err
	}
	return a, c, nil
}

func AdminLabelUpdateField(where string, data interface{}) error {
	upd_res := db.Mysql.Model(&Label{}).Where(where).Updates(data)
	if upd_res.Error != nil {
		return upd_res.Error
	}
	if upd_res.RowsAffected > 0 {
		return nil
	}
	return errors.New("更新失败")
}

func AdminLabelCreateOrUpdate(id int, where string, data interface{}) error {
	l := db.Mysql.Model(&Label{})
	if id > 0 {
		upd := l.Where(where).Updates(data)
		if upd.Error != nil {
			return upd.Error
		}
		if upd.RowsAffected > 0 {
			return nil
		}
		return errors.New("标签更新失败")
	} else {
		add := l.Create(data)
		if add.Error != nil {
			return add.Error
		}
		if add.RowsAffected > 0 {
			return nil
		}
		return errors.New("标签添加失败")
	}
}
