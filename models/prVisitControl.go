package models

type PrVisitControl struct {
	Id         int    `gorm:"column(id)" json:"id"`
	ParentId   int    `gorm:"column(parent_id)" json:"parent_id"`
	Icon       string `gorm:"column(icon)" json:"icon"`
	CatName    string `gorm:"column(cat_name)" json:"cat_name"`
	Content    string `gorm:"column(content)" json:"content"`
	Order      int    `gorm:"column(order)" json:"order"`
	IsShow     int    `gorm:"column(is_show)" json:"is_show"`
	IsDel      int    `gorm:"column(is_del)" json:"is_del"`
	AddTime    uint64 `gorm:"column(add_time)" json:"add_time"`
	UpdateTime uint64 `gorm:"column(update_time)" json:"update_time"`
}

func (*PrVisitControl) TableName() string {
	return "blog_pr_visit_control"
}

