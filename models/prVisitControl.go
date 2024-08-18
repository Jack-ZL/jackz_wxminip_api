package models

import (
	"blog_api/db"
	"blog_api/utils"
	"time"
)

type PrVisitControl struct {
	db.BaseModel
	RandStr   string    `sql:"type:varchar(20)" gorm:"column(rand_str)" json:"rand_str" comment:"随机串"`
	ValidTime time.Time `sql:"type:timestamp;default:'0000-00-00 00:00:00'" gorm:"column(valid_time)" json:"valid_time" comment:"有效期（截至时间）"`
}

func AdminPrVisit(limit, offset int, field, keyword string) ([]PrVisitControl, int64) {
	var a []PrVisitControl
	var c int64
	l := db.Mysql.Model(&PrVisitControl{})
	if keyword != "" {
		ids, err := db.SearchKeyword(keyword, utils.ES_LABEL_INDEX)
		if err != nil {
			return a, 0
		}
		l.Where("id in (?)", ids)
	}
	l.Count(&c)
	l.Select(field).Order("create_time desc").Limit(limit).Offset(offset).Scan(&a)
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
		if pvc.ValidTime.Before(time.Now()) {
			return true, nil
		}
		return false, nil
	}
	err = pvl.Create()
	if err != nil {
		return false, err
	}
	return false, nil
}
