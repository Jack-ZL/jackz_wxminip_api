package store

import (
	"blog_api/db"
	"blog_api/params"
	"blog_api/utils"
	"fmt"
	"time"
)

type Project struct {
	db.BaseModel
	ProjectName string    `gorm:"type:varchar(100);not null;default:''" json:"project_name" comment:"项目名称"`
	FromCompany int64     `gorm:"type:int(10);not null;default:0" json:"from_company" comment:"所属公司"`
	ProjectUrl  string    `gorm:"type:varchar(100);not null;default:''" json:"project_url" comment:"项目链接"`
	StartTime   time.Time `gorm:"type:timestamp;default:'0000-00-00 00:00:00'" json:"start_time" comment:"项目开始时间"`
	EndTime     time.Time `gorm:"type:timestamp;default:'0000-00-00 00:00:00'" json:"end_time" comment:"项目结束时间"`
	ProjectDesc string    `gorm:"type:text;not null;default:''" json:"project_desc" comment:"项目描述"`
}

type ProjectWithCompanyName struct {
	Project
	FromCompanyName string `json:"from_company_name"`
}

func (p *Project) List(limit, offset int, filter map[string]interface{}) ([]*ProjectWithCompanyName, int64, error) {
	sel := db.Mysql.Table("projects p")
	var list []*ProjectWithCompanyName
	var count int64
	fmt.Println(filter)
	for k, v := range filter {
		if k == "keyword" {
			sel = sel.Where("p.project_name like ?", "%"+v.(string)+"%")
			continue
		}
		if k == "all" {
			sel = sel.Where("p.from_company > 0")
			continue
		}
		sel = sel.Where(fmt.Sprintf("p.%v = %v", k, v))
	}
	sel.Joins("left join work_experiences w on p.from_company = w.id").Select("p.*, w.company as from_company_name")
	err := sel.Count(&count).Error
	if err != nil {
		return nil, 0, err
	}

	if limit != utils.NO_LIMIT && offset != utils.NO_OFFSET {
		err = sel.Order("p.start_time desc").Offset(offset).Limit(limit).Find(&list).Error
	} else {
		err = sel.Order("p.start_time desc").Find(&list).Error
	}
	if err != nil {
		return nil, 0, err
	}
	return list, count, err
}

func (p *Project) ConvertToRsp() *params.AdminUserProject {
	return &params.AdminUserProject{
		Id:          p.Id,
		CreatedAt:   p.CreatedAt.Format(utils.TIME_FORMAT_FULL),
		UpdatedAt:   p.UpdatedAt.Format(utils.TIME_FORMAT_FULL),
		ProjectName: p.ProjectName,
		FromCompany: p.FromCompany,
		ProjectUrl:  p.ProjectUrl,
		StartTime:   p.StartTime.Format(utils.TIME_FORMAT_Y_M),
		EndTime:     p.EndTime.Format(utils.TIME_FORMAT_Y_M),
		ProjectDesc: p.ProjectDesc,
	}
}

func (p *ProjectWithCompanyName) ConvertToRsp(workContent []string) *params.AdminUserProject {
	rsp := p.Project.ConvertToRsp()
	rsp.FromCompanyName = p.FromCompanyName
	rsp.WorkContent = workContent
	return rsp
}
