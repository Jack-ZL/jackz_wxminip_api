package models

import "blog_api/db"

type Article struct {
	Id         uint64 `gorm:"column(id)" json:"id"`
	Name       string `gorm:"column(name)" json:"name"`
	Username   string `gorm:"column(username)" json:"username"`
	Password   string `gorm:"column(password)" json:"password"`
	Salt       string `gorm:"column(salt)" json:"salt"`
	RoleId     int    `gorm:"column(role_id)" json:"role_id"`
	Email      string `gorm:"column(email)" json:"email"`
	AddTime    uint64 `gorm:"column(add_time)" json:"add_time"`
	UpdateTime uint64 `gorm:"column(update_time)" json:"update_time"`
}

func (*Article) TableName() string {
	return "blog_article"
}

func ArtCount() int64 {
	var ac int64
	db.Mysql.Model(&Article{}).Where("is_del", 0).Count(&ac)
	return ac
}