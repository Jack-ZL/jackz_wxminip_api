package main

import (
	"blog_api/db"
	"blog_api/models"
)

func main() {
	db.Mysql.LogMode(true)

	db.Mysql.AutoMigrate(&models.Admin{})
}
