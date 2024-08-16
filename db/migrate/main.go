package main

import (
	"blog_api/db"
	"blog_api/models"
)

// 生成表
func main() {
	db.Mysql.LogMode(true)

	db.Mysql.AutoMigrate(&models.Admin{})
	db.Mysql.AutoMigrate(&models.Article{})
	db.Mysql.AutoMigrate(&models.Category{})
	db.Mysql.AutoMigrate(&models.Label{})
	db.Mysql.AutoMigrate(&models.PageVisitLog{})
	db.Mysql.AutoMigrate(&models.Power{})
	db.Mysql.AutoMigrate(&models.PrVisitControl{})
	db.Mysql.AutoMigrate(&models.Role{})
	db.Mysql.AutoMigrate(&models.Set{})
}
