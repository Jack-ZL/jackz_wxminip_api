package store

import (
	"blog_api/db"
	"blog_api/utils"
	"encoding/json"
	"fmt"
	"gorm.io/gorm"
	"time"
)

// 页面访问日志表
type PageVisitLog struct {
	db.BaseModel
	Ip         string    `gorm:"type:varchar(100);not null;default:''" json:"ip"`
	Ip2int     uint64    `gorm:"type:bigint(20);not null;default:0" json:"ip2int"`
	Location   string    `gorm:"type:varchar(50);not null;default:''" json:"location"`
	Client     string    `gorm:"type:text;not null;default:''" json:"client"`
	VisitTimes int64     `gorm:"type:int(10);not null;default:0" json:"visit_times"`
	Page       string    `gorm:"type:varchar(100);not null;default:''" json:"page"`
	Log        string    `gorm:"type:text;not null;default:''" json:"log"`
	LatelyTime time.Time `gorm:"type:timestamp;not null;default:'0000-00-00 00:00:00'" json:"lately_time"`
}

var CODE2ERROR = []string{
	1000: "请求/pr页面：t参数为空",
	1001: "请求/pr页面：t参数错误",
	1002: "浏览文章",
}

type ArtDoc struct {
	Id    uint64 `gorm:"column(id)" json:"id"`
	Title string `gorm:"column(title)" json:"title"`
}

/**
 * RecodeViewLog
 * @Description: 记录访问日志和次数
 * @Author: Jazk-Z
 * @param log
 * @param view_type
 */
func RecodeViewLog(log PageVisitLog, art_id string, view_type int) {
	// es创建索引
	var art ArtDoc
	db.Mysql.Model(&Book{}).Where("id", art_id).Find(&art)

	// 记录访问日志
	var ac int64
	db.Mysql.Model(&PageVisitLog{}).Where("ip2int", log.Ip2int).Count(&ac)
	if ac > 0 {
		db.Mysql.Model(&PageVisitLog{}).Where("ip2int = ? and page = ?", log.Ip2int, log.Page).Updates(map[string]interface{}{
			"lately_time": time.Now().Unix(),
			"visit_times": gorm.Expr("visit_times+?", 1),
		})
	} else {
		db.Mysql.Model(&PageVisitLog{}).Create(&log)
	}

	// 发送邮件提醒
	if view_type == 1 {
		// 邮件接收方，可以是多个接收人
		mailTo := []string{
			"zhaolongspace@163.com",
		}
		subject := "Blog_Waring_Log" // 邮件主题
		body, _ := json.Marshal(log) // 邮件正文

		err := utils.SendMail(mailTo, subject, string(body))
		if err != nil {
			fmt.Println("发送邮件失败")
		}
	}
}

func AdminPvl(limit, offset int, field string, filter map[string]interface{}) ([]*PageVisitLog, int64, error) {
	var a []*PageVisitLog
	var c int64
	l := db.Mysql.Model(&PageVisitLog{})

	err := l.Count(&c).Error
	if err != nil {
		return nil, 0, err
	}

	err = l.Select(field).Order("created_at desc").Limit(limit).Offset(offset).Find(&a).Error
	if err != nil {
		return nil, 0, err
	}
	return a, c, nil
}

func (l *PageVisitLog) Create() error {
	fmt.Println(l)
	err := db.Mysql.Model(PageVisitLog{}).Create(l).Error
	return err
}
