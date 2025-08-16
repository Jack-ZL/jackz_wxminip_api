package store

import (
	"blog_api/db"
	"blog_api/params"
	"blog_api/utils"
	"fmt"
	"time"
)

type WorkExperience struct {
	db.BaseModel
	Company      string    `gorm:"type:varchar(100);not null;default:''" json:"company" comment:"公司名称"`
	CompanyType  string    `gorm:"type:varchar(30);not null;default:''" json:"company_type" comment:"公司类型"`
	StartTime    time.Time `gorm:"type:timestamp;default:'0000-00-00 00:00:00'" json:"start_time" comment:"入职时间"`
	EndTime      time.Time `gorm:"type:timestamp;default:'0000-00-00 00:00:00'" json:"end_time" comment:"离职时间"`
	PositionHeld string    `gorm:"type:varchar(30);not null;default:''" json:"position_held" comment:"担任职位"`
	Location     string    `gorm:"type:text;not null;default:''" json:"location" comment:"所在地"`
	ComDesc      string    `gorm:"type:text;not null;default:''" json:"com_desc" comment:"公司描述"`
}

func (w *WorkExperience) List(limit, offset int, filter map[string]interface{}) ([]*WorkExperience, int64, error) {
	sel := db.Mysql.Model(WorkExperience{})
	var list []*WorkExperience
	var count int64
	for k, v := range filter {
		if k == "keyword" {
			sel = sel.Where("company like ? or Location like ?", "%"+v.(string)+"%", "%"+v.(string)+"%")
		}
		sel = sel.Where(fmt.Sprintf("%v = `%v`", k, v))
	}

	err := sel.Count(&count).Error
	if err != nil {
		return nil, 0, err
	}

	if limit != utils.NO_LIMIT && offset != utils.NO_OFFSET {
		err = sel.Order("start_time desc").Offset(offset).Limit(limit).Find(&list).Error
	} else {
		err = sel.Order("start_time desc").Find(&list).Error
	}
	if err != nil {
		return nil, 0, err
	}
	return list, count, err
}

func (w *WorkExperience) ConvertToRsp(positionDesc []string) *params.WorkExperienceItem {
	return &params.WorkExperienceItem{
		Id:           w.Id,
		Company:      w.Company,
		CompanyType:  w.CompanyType,
		StartTime:    w.StartTime.Format(utils.TIME_FORMAT_Y_M2),
		EndTime:      w.EndTime.Format(utils.TIME_FORMAT_Y_M2),
		PositionHeld: w.PositionHeld,
		Location:     w.Location,
		ComDesc:      w.ComDesc,
		PositionDesc: positionDesc,
	}
}
