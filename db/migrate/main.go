package main

import (
	"blog_api/db"
	"blog_api/store"
)

// 生成表
func main() {
	db.Mysql.AutoMigrate(&store.Admin{})
	db.Mysql.AutoMigrate(&store.Book{})
	db.Mysql.AutoMigrate(&store.Label{})
	db.Mysql.AutoMigrate(&store.Menu{})
	db.Mysql.AutoMigrate(&store.PageVisitLog{})
	db.Mysql.AutoMigrate(&store.PersonalResumeUrl{})
	db.Mysql.AutoMigrate(&store.Project{})
	db.Mysql.AutoMigrate(&store.Set{})
	db.Mysql.AutoMigrate(&store.Skill{})
	db.Mysql.AutoMigrate(&store.WorkExperience{})
}
