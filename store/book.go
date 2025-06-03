package store

import (
	"blog_api/db"
	"blog_api/params"
	"blog_api/utils"
	"fmt"
)

type Book struct {
	db.BaseModel
	Name     string `gorm:"type:varchar(256);not null;default:''" json:"name" comment:"书名"`
	Author   string `gorm:"type:varchar(256);not null;default:''" json:"author" comment:"作者"`
	LabelId  int64  `gorm:"type:int(10);not null;default:0" json:"label_id" comment:"标签id"`
	CoverImg string `gorm:"type:varchar(256);not null;default:''" json:"cover_img" comment:"封面图片"`
	IsRead   int    `gorm:"type:tinyint(1);not null;default:0" json:"is_read" comment:"是否读过：0-未读，1-已读，2-在读"`
	IsShow   int    `gorm:"type:tinyint(1);not null;default:0" json:"is_show" comment:"是否显示：0-屏蔽，1-显示"`
	Evaluate string `gorm:"type:varchar(256);not null;default:''" json:"evaluate" comment:"我的评价"`
}

type BookItem struct {
	Book
	LabelName string `json:"label_name"`
}

func (b *Book) List(limit, offset int, filter map[string]interface{}) ([]*BookItem, int64, error) {
	sel := db.Mysql.Table("books b")
	var list []*BookItem
	var count int64
	for k, v := range filter {
		if k == "keyword" {
			if v.(string) != "" {
				sel = sel.Where("b.name like ? or b.author like ?", "%"+v.(string)+"%", "%"+v.(string)+"%")
			}
			continue
		} else {
			sel = sel.Where(fmt.Sprintf("b.%v = `%v`", k, v))
		}
	}

	sel = sel.Joins("left join labels l on b.label_id = l.id").Select("b.*, l.label_name")

	err := sel.Count(&count).Error
	if err != nil {
		return nil, 0, err
	}

	if limit != utils.NO_LIMIT && offset != utils.NO_OFFSET {
		err = sel.Order("created_at desc").Offset(offset).Limit(limit).Find(&list).Error
	} else {
		err = sel.Order("created_at desc").Find(&list).Error
	}
	if err != nil {
		return nil, 0, err
	}
	return list, count, err
}

func (b *BookItem) ConvertToRsp() *params.BookItem {
	return &params.BookItem{
		Author:    b.Author,
		CoverImg:  b.CoverImg,
		CreatedAt: b.CreatedAt.Unix(),
		Evaluate:  b.Evaluate,
		Id:        b.Id,
		IsRead:    b.IsRead,
		IsShow:    b.IsShow,
		LabelId:   b.LabelId,
		LabelName: b.LabelName,
		Name:      b.Name,
		UpdatedAt: b.UpdatedAt.Unix(),
	}
}
