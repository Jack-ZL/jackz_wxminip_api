package models

type PrVisitControl struct {
	Id          int    `gorm:"column(id)" json:"id"`
	RandStr     string `gorm:"column(rand_str)" json:"rand_str"`
	CreateTime  uint64 `gorm:"column(create_time)" json:"create_time"`
	ValidTime   uint64 `gorm:"column(valid_time)" json:"valid_time"`
	InvalidTime uint64 `gorm:"column(invalid_time)" json:"invalid_time"`
}

func (*PrVisitControl) TableName() string {
	return "blog_pr_visit_control"
}
