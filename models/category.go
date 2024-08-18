package models

import (
	"blog_api/db"
	"blog_api/utils"
)

type Category struct {
	db.BaseModel
	ParentId int64  `sql:"type:bigint(20);default:0" gorm:"column(parent_id)" json:"parent_id" comment:"父级分类id"`
	Icon     string `sql:"type:varchar(50);default:''" gorm:"column(icon)" json:"icon" comment:"分类图标icon"`
	CatName  string `sql:"type:varchar(64);default:''" gorm:"column(cat_name)" json:"cat_name" comment:"分类名称"`
	Content  string `sql:"type:varchar(100);default:''" gorm:"column(content)" json:"content" comment:"分类简介"`
	Order    int    `sql:"type:tinyint(2);default:0" gorm:"column(order)" json:"order" comment:"排序：越小越靠前"`
	IsShow   int    `sql:"type:tinyint(1);default:0" gorm:"column(is_show)" json:"is_show" comment:"是否显示：0-不显示，1-显示"`
	IsDel    int    `sql:"type:tinyint(1);default:0" gorm:"column(is_del)" json:"is_del" comment:"是否删除：0-不删除，1-删除"`
}

/**
 * CategoryTree
 * @Description: 首页栏目分类树
 * @Author: Jazk-Z
 * @return []map[string]interface{}
 */
func CategoryTree() []map[string]interface{} {
	var pp []Category
	db.Mysql.Model(&Category{}).Where("is_show = 1 and is_del = 0 and parent_id = 0").Order("`order`").Find(&pp)

	var cp []Category
	db.Mysql.Model(&Category{}).Where("is_show = 1 and is_del = 0 and parent_id > 0").Order("`order`").Find(&cp)

	var data []map[string]interface{}
	for _, v := range pp {
		item := make(map[string]interface{})
		item["id"] = v.Id
		item["icon"] = v.Icon
		item["cat_name"] = v.CatName
		item["order"] = v.Order
		var child []map[string]interface{}

		for _, vv := range cp {
			if vv.ParentId == v.Id {
				citem := make(map[string]interface{})
				citem["id"] = vv.Id
				citem["icon"] = vv.Icon
				citem["cat_name"] = vv.CatName
				citem["order"] = vv.Order
				child = append(child, citem)
			}
		}
		item["child"] = child
		data = append(data, item)
	}
	return data
}

type CatB struct {
	Id   int64  `gorm:"column(id)" json:"id"`
	Name string `gorm:"column(name)" json:"name"`
}

/**
 * CatBreadcrumb
 * @Description: 首页面包屑
 * @Author: Jazk-Z
 * @param cat
 * @return []CatB
 */
func CatBreadcrumb(cid, lid int) []CatB {
	var catb []CatB
	cc := CatB{}
	cc.Id = 0
	cc.Name = "全部"
	if (cid + lid) == 0 {
		catb = append(catb, cc)
		return catb
	}
	if cid > 0 {
		var c Category
		db.Mysql.Model(&Category{}).Where("id", cid).Scan(&c)
		if c.ParentId == 0 {
			catb = append(catb, cc)

			cc.Id = c.Id
			cc.Name = c.CatName
			catb = append(catb, cc)
		} else {
			var ctmp Category
			db.Mysql.Model(&Category{}).Where("id", c.ParentId).Scan(&ctmp)
			cc.Id = ctmp.Id
			cc.Name = ctmp.CatName
			catb = append(catb, cc)

			cc.Id = c.Id
			cc.Name = c.CatName
			catb = append(catb, cc)
		}
		return catb
	}
	if lid > 0 {
		catb = append(catb, cc)

		var l Label
		db.Mysql.First(&l, lid)
		cc.Id = l.Id
		cc.Name = l.LabelName
		catb = append(catb, cc)
		return catb
	}
	return catb

}

func AdminCategoryList(limit, offset int, field, keyword string) ([]Category, int64) {
	var a []Category
	var c int64
	l := db.Mysql.Model(&Category{})
	if keyword != "" {
		ids, err := db.SearchKeyword(keyword, utils.ES_CATEGORY_INDEX)
		if err != nil {
			return a, 0
		}
		l.Where("id in (?)", ids)
	}
	l.Count(&c)
	l.Select(field).Order("add_time desc").Limit(limit).Offset(offset).Scan(&a)
	return a, c
}

type User struct {
	Id       int    `json:"id"`
	UserName string `json:"user_name"`
	Age      int    `json:"age"`
	Password string `json:"password"`
}

type TmpUser struct {
	Id       int    `json:"id"`
	UserName string `json:"user_name"`
}

func TestGetUsers(limit, offset int) ([]*User, int64, error) {
	var res []*User
	var total int64
	err := db.Mysql.Table("users").Count(&total).Select([]string{"*"}).Limit(limit).Offset(offset).Find(&res).Error
	if err != nil {
		return nil, 0, err
	}

	return res, total, nil
}
