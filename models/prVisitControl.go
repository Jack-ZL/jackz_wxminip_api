package models

import (
	"blog_api/db"
	"blog_api/utils"
	"errors"
	"fmt"
	"time"
)

type PrVisitControl struct {
	db.BaseModel
	RandStr   string    `sql:"type:varchar(20)" gorm:"column(rand_str)" json:"rand_str" comment:"随机串"`
	ValidTime time.Time `sql:"type:timestamp;default:'0000-00-00 00:00:00'" gorm:"column(valid_time)" json:"valid_time" comment:"有效期（截至时间）"`
}

func AdminPrVisit(limit, offset int, field string, filter map[string]interface{}) ([]PrVisitControl, int64) {
	var a []PrVisitControl
	var c int64
	l := db.Mysql.Model(&PrVisitControl{})

	keyword, ok := filter["keyword"]
	if ok && keyword != "" {
		ids, err := db.SearchKeyword(keyword.(string), utils.ES_LABEL_INDEX)
		if err != nil {
			return a, 0
		}
		l.Where("id in (?)", ids)
	}
	l.Count(&c)
	l.Select(field).Order("created_at desc").Limit(limit).Offset(offset).Scan(&a)
	return a, c
}

func (p *PrVisitControl) AddPrVisitControl() error {
	err := db.Mysql.Model(PrVisitControl{}).Create(p).Error
	if err != nil {
		return err
	}
	return nil
}

func (p *PrVisitControl) PrValidTimeCheck(pvl *PageVisitLog) (bool, error) {
	pvc := new(PrVisitControl)
	err := db.Mysql.Model(PrVisitControl{}).Where("rand_str", p.RandStr).Find(&pvc).Error
	if err != nil {
		return false, err
	}

	if pvc != nil && pvc.Id > 0 {
		if pvc.ValidTime.After(time.Now()) {
			fmt.Println("链接有效")
			return true, nil
		}
		fmt.Println("链接失效")
		return false, nil
	}
	err = pvl.Create()
	if err != nil {
		return false, err
	}
	return false, nil
}

func (p *PrVisitControl) Update(id string) error {
	var cnt int64
	err := db.Mysql.Model(PrVisitControl{}).Where("id", id).Count(&cnt).Error
	if err != nil {
		return err
	}
	if cnt == 0 {
		return errors.New("链接不存在")
	}

	err = db.Mysql.Model(PrVisitControl{}).Where("id", id).UpdateColumn("valid_time", "0000-00-00 00:00:00").Error
	if err != nil {
		return err
	}
	return nil
}
