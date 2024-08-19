package models

import (
	"blog_api/db"
)

type Admin struct {
	db.BaseModel
	Name     string `sql:"type:varchar(50)" gorm:"column(name)" json:"name" comment:"管理员姓名"`
	Username string `sql:"type:varchar(50)" gorm:"column(username)" json:"username" comment:"登录用户名"`
	Password string `sql:"type:varchar(128)" gorm:"column(password)" json:"password" comment:"密码"`
	Salt     string `sql:"type:varchar(10)" gorm:"column(salt)" json:"salt" comment:"加盐"`
	RoleId   int    `sql:"type:int(10);default:0" gorm:"column(role_id)" json:"role_id" comment:"角色id"`
	Email    string `sql:"type:varchar(50);default:''" gorm:"column(email)" json:"email" comment:"邮箱"`
}

func GetMysqlVersion() (string, error) {
	var version string
	err := db.Mysql.Raw("SELECT VERSION()").Scan(&version).Error
	if err != nil {
		return "", err
	}
	return version, nil
}

/**
 * AdminUserInfo
 * @Description: 后台登录用户信息
 * @Author: Jazk-Z
 * @param where
 * @return Admin
 * @return int64
 */
func AdminUserInfo(where string) (Admin, error) {
	var a Admin
	sel := db.Mysql.Model(&Admin{}).Where(where).Find(&a).Error
	if sel != nil {
		return a, sel
	}
	return a, nil
}

func AdminUserUpdate(data interface{}, where string) error {
	upd := db.Mysql.Model(&Admin{}).Where(where).Updates(data)
	return upd.Error
}
