package models

import (
	"blog_api/db"
	"blog_api/utils"
	"encoding/json"
	"fmt"
	"gorm.io/gorm"
	"time"
)

type PageVisitLog struct {
	db.BaseModel
	Ip         string    `sql:"type:varchar(100)" gorm:"column(ip)" json:"ip"`
	Ip2int     uint64    `sql:"type:bigint(20)" gorm:"column(ip2int)" json:"ip2int"`
	Location   string    `sql:"type:varchar(50)" gorm:"column(location)" json:"location"`
	Client     string    `sql:"type:text" gorm:"column(client)" json:"client"`
	VisitTimes int       `sql:"type:int(10);default:0" gorm:"column(visit_times)" json:"visit_times"`
	Page       string    `sql:"type:varchar(100)" gorm:"column(page)" json:"page"`
	Log        string    `sql:"type:text" gorm:"column(log)" json:"log"`
	LatelyTime time.Time `sql:"type:timestamp;default:'0000-00-00 00:00:00'" gorm:"column(lately_time)" json:"lately_time"`
}

var CODE2ERROR = []string{
	1000: "请求/pr页面：t参数为空",
	1001: "请求/pr页面：t参数错误",
	1002: "浏览文章",
}

/**
 * AddPageVisitLog
 * @Description: 点击文章——添加访问日志
 * @Author: Jazk-Z
 * @param log
 * @param art_id
 * @param view_type
 * @return int64
 */
func AddPageVisitLog(log PageVisitLog, art_id string, view_type int) bool {
	// 协程处理日志问题
	go RecodeViewLog(log, art_id, view_type)
	// 更新文章浏览次数
	db.Mysql.Model(&Article{}).Where("id", art_id).Update("view_numbers", gorm.Expr("view_numbers +1"))
	db.RedisZIncrBy(utils.ARTILCE_TOP, 1, art_id)

	return true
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
	db.Mysql.Model(&Article{}).Where("id", art_id).Find(&art)
	art_doc, _ := json.Marshal(art)
	is_has := db.FindIndex(art_id, utils.ES_ARTILCE_INDEX)
	fmt.Println("es—index是否存在", is_has)
	// if !is_has {
	res, err := db.CreateIndex(art_id, string(art_doc), utils.ES_ARTILCE_INDEX)
	fmt.Println("es创建索引：", res, err)
	// }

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

	keyword, ok := filter["keyword"]
	if ok && keyword != "" {
		ids, err := db.SearchKeyword(keyword.(string), utils.ES_LABEL_INDEX)
		if err != nil {
			return nil, 0, err
		}
		l = l.Where("id in (?)", ids)
	}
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
	err := db.Mysql.Model(PageVisitLog{}).Create(l).Error
	return err
}
