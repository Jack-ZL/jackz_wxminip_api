package store

import (
	"blog_api/db"
	"errors"
	"fmt"
	"time"
)

type PersonalResumeUrl struct {
	db.BaseModel
	Url       string    `gorm:"type:varchar(100);not null" json:"url" comment:"访问链接"`
	RandStr   string    `gorm:"type:varchar(20);not null;default:''" json:"rand_str" comment:"随机串"`
	ValidTime time.Time `gorm:"type:timestamp;not null;default:'0000-00-00 00:00:00'" json:"valid_time" comment:"有效期（截至时间）"`
}

func AdminPrVisit(limit, offset int, field string, filter map[string]interface{}) ([]PersonalResumeUrl, int64) {
	var a []PersonalResumeUrl
	var c int64
	l := db.Mysql.Model(&PersonalResumeUrl{})

	l.Count(&c)
	l.Select(field).Order("created_at desc").Limit(limit).Offset(offset).Scan(&a)
	return a, c
}

func (p *PersonalResumeUrl) AddPersonalResumeUrl() error {
	err := db.Mysql.Model(PersonalResumeUrl{}).Create(p).Error
	if err != nil {
		return err
	}
	return nil
}

func (p *PersonalResumeUrl) PrValidTimeCheck(pvl *PageVisitLog) (bool, error) {
	pvc := new(PersonalResumeUrl)
	err := db.Mysql.Model(PersonalResumeUrl{}).Where("rand_str", p.RandStr).Find(&pvc).Error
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
	//err = pvl.Create()
	//if err != nil {
	//	return false, err
	//}
	return false, nil
}

func (p *PersonalResumeUrl) Update(id string) error {
	var cnt int64
	err := db.Mysql.Model(PersonalResumeUrl{}).Where("id", id).Count(&cnt).Error
	if err != nil {
		return err
	}
	if cnt == 0 {
		return errors.New("链接不存在")
	}

	err = db.Mysql.Model(PersonalResumeUrl{}).Where("id", id).UpdateColumn("valid_time", "0000-00-00 00:00:00").Error
	if err != nil {
		return err
	}
	return nil
}
