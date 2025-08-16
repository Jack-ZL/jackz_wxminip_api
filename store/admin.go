package store

import (
	"blog_api/db"
	"blog_api/params"
	"blog_api/utils"
	"strings"
	"time"
)

type Admin struct {
	db.BaseModel
	Name              string    `gorm:"type:varchar(50);not null;default:''" json:"name" comment:"管理员姓名"`
	Username          string    `gorm:"type:varchar(50);not null;default:''" json:"user_name" comment:"登录用户名"`
	School            string    `gorm:"type:varchar(100);not null;default:''" json:"school" comment:"毕业院校"`
	Password          string    `gorm:"type:varchar(128);not null;default:''" json:"password" comment:"密码"`
	Education         string    `gorm:"type:varchar(10);not null;default:''" json:"education" comment:"学历"`
	Major             string    `gorm:"type:varchar(50);not null;default:''" json:"major" comment:"专业"`
	LanguageAbilities string    `gorm:"type:varchar(50);not null;default:''" json:"language_abilities" comment:"语言能力"`
	Salt              string    `gorm:"type:varchar(10);not null;default:''" json:"salt" comment:"加盐"`
	Email             string    `gorm:"type:varchar(100);not null;default:''" json:"email" comment:"邮箱"`
	Birthplace        string    `gorm:"type:varchar(100);not null;default:''" json:"birthplace" comment:"籍贯"`
	Mobile            string    `gorm:"type:char(11);not null;default:''" json:"mobile" comment:"手机号"`
	Gender            int       `gorm:"type:tinyint(1);not null;default:0" json:"gender" comment:"性别：0-女，1-男"`
	Birthday          time.Time `gorm:"type:timestamp;default:'0000-00-00 00:00:00'" json:"birthday" comment:"出生年月"`
	SkillTag          string    `gorm:"type:varchar(200);not null;default:''" json:"skill_tag" comment:"技能标签"`
}

type Skill struct {
	db.BaseModel
	Desc       string `gorm:"type:varchar(200);not null;default:''" json:"desc"`
	Type       int    `gorm:"type:tinyint(1);not null;default:0" json:"type" comment:"1-个人，2-项目，3-公司"`
	RelationId int64  `gorm:"type:int(10);not null;default:0" json:"relation_id" comment:"关联id"`
	Order      int    `gorm:"type:tinyint(3);not null;default:0" json:"order" comment:"排序：越小越靠前"`
	IsShow     int    `gorm:"type:tinyint(1);not null;default:0" json:"is_show" comment:"是否显示：0-不显示，1-显示"`
}

func (s *Skill) GetSkillByRelationIds(relationIds []int64, typeInt int) ([]*Skill, error) {
	var a []*Skill
	err := db.Mysql.Model(&Skill{}).Where("relation_id in (?) and `type` = ?", relationIds, typeInt).Find(&a).Error
	if err != nil {
		return nil, err
	}
	return a, nil
}

func (a *Admin) AdminUserInfoByValue(value string) (*Admin, error) {
	info := new(Admin)
	err := db.Mysql.Model(&Admin{}).Where("username = ? or email = ? or mobile = ?", value, value, value).First(&info).Error
	if err != nil {
		return nil, err
	}
	return info, nil
}

func (a *Admin) GetMysqlVersion() (string, error) {
	var version string
	err := db.Mysql.Raw("SELECT VERSION()").Scan(&version).Error
	if err != nil {
		return "", err
	}
	return version, nil
}

func AdminUserInfo(where string) (*Admin, error) {
	var a *Admin
	err := db.Mysql.Model(&Admin{}).Where(where).Find(&a).Error
	if err != nil {
		return nil, err
	}
	return a, nil
}

func AdminUserUpdate(data interface{}, where string) error {
	upd := db.Mysql.Model(&Admin{}).Where(where).Updates(data)
	return upd.Error
}

func (s *Admin) AdminUserSkill(relationId int64) ([]*Skill, error) {
	var as []*Skill
	err := db.Mysql.Model(&Skill{}).Where("relation_id = ? and type = 1 and is_show = 1", relationId).Order("`order`").Find(&as).Error
	if err != nil {
		return nil, err
	}
	return as, nil
}

func (a *Admin) ConvertToRsp() *params.AdminUserInfoWithSkill {
	data := &params.AdminUserInfoWithSkill{
		Birthday:          a.Birthday.Format(utils.TIME_FORMAT_Y_M),
		Birthplace:        a.Birthplace,
		CreatedAt:         a.CreatedAt.Format(utils.TIME_FORMAT_Y_M),
		UpdatedAt:         a.UpdatedAt.Format(utils.TIME_FORMAT_Y_M),
		Education:         a.Education,
		Email:             a.Email,
		Gender:            a.Gender,
		Id:                a.Id,
		LanguageAbilities: a.LanguageAbilities,
		Major:             a.Major,
		Mobile:            a.Mobile,
		Name:              a.Name,
		School:            a.School,
	}
	if a.SkillTag != "" {
		data.SkillTags = strings.Split(a.SkillTag, ",")
	}
	return data
}
