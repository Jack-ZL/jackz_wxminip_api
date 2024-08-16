package models

import "blog_api/db"

type Role struct {
	db.BaseModel
	RoleName string `sql:"type:varchar(20)" gorm:"column(role_name)" json:"role_name"`
}
