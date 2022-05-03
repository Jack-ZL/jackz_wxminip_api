package models

type Set struct {
	Id         int    `gorm:"column(id)" json:"id"`
	Key        string `gorm:"column(key)" json:"key"`
	Value      string `gorm:"column(value)" json:"value"`
	Status     int    `gorm:"column(status)" json:"status"`
	Remark     string `gorm:"column(remark)" json:"remark"`
	CreateTime uint64 `gorm:"column(create_time)" json:"create_time"`
	UpdateTime uint64 `gorm:"column(update_time)" json:"update_time"`
}

func (*Set) TableName() string {
	return "blog_set"
}
