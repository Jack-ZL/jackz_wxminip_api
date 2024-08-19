package models

import (
	"blog_api/db"
	"blog_api/utils"
	"strconv"
)

type Article struct {
	db.BaseModel
	Title       string `sql:"type:varchar(256)" gorm:"column(title)" json:"title" comment:"文章标题"`
	Content     string `sql:"type:text" gorm:"column(content)" json:"content" comment:"文章内容"`
	Author      string `sql:"type:varchar(256);default:''" gorm:"column(author)" json:"author" comment:"作者"`
	LabelId     int64  `sql:"type:bigint(20);default:0" gorm:"column(label_id)" json:"label_id" comment:"标签id"`
	CatId       int64  `sql:"type:bigint(20);default:0" gorm:"column(cat_id)" json:"cat_id" comment:"分类id"`
	CoverImg    string `sql:"type:varchar(256)" gorm:"column(cover_img)" json:"cover_img" comment:"封面图片"`
	IsHot       int    `sql:"type:tinyint(1);default:0" gorm:"column(is_hot)" json:"is_hot" comment:"是否推荐：0-不推荐，1-推荐"`
	IsShow      int    `sql:"type:tinyint(1);default:0" gorm:"column(is_show)" json:"is_show" comment:"是否显示：0-不显示，1-显示"`
	IsDel       int    `sql:"type:tinyint(1);default:0" gorm:"column(is_del)" json:"is_del" comment:"是否删除：0-不删除，1-删除"`
	ViewNumbers int64  `sql:"type:int(10);default:0" gorm:"column(view_numbers)" json:"view_numbers"  comment:"文章被浏览次数"`
}

type HotArt struct {
	Id          uint64 `gorm:"column(id)" json:"id"`
	Title       string `gorm:"column(title)" json:"title"`
	CatId       int    `gorm:"column(cat_id)" json:"cat_id"`
	ViewNumbers int    `gorm:"column(view_numbers)" json:"view_numbers"`
}

/**
 * HotArticleList
 * @Description: 首推荐文章列表
 * @Author: Jazk-Z
 * @param limit
 * @return []HotArt
 */
func HotArticleList(limit string) []HotArt {
	li, _ := strconv.Atoi(limit)
	hot_art_exixt, _ := db.RedisExists(utils.ARTILCE_TOP)
	sel := db.Mysql.Model(&Article{})
	var hotart []HotArt
	if hot_art_exixt == 0 {
		sel.Where("is_show = ? and is_del = ?", 1, 0)
		sel.Order("view_numbers desc").Limit(li).Scan(&hotart)
		var member struct {
			Score  float64
			Member interface{}
		}
		for _, v := range hotart {
			member.Score = float64(v.ViewNumbers)
			member.Member = v.Id
			db.RedisZAdd(utils.ARTILCE_TOP, member)
		}
	} else {
		hot_art_ids, _ := db.RedisZRevRange(utils.ARTILCE_TOP, 0, -1)
		sel.Where("is_show = ? and is_del = ?", 1, 0)
		sel.Where("id in (?)", hot_art_ids)
		sel.Order("view_numbers desc").Limit(li).Scan(&hotart)
	}
	return hotart
}

func ArtCount() (int64, error) {
	var ac int64
	err := db.Mysql.Model(&Article{}).Where("is_del", 0).Count(&ac).Error
	if err != nil {
		return 0, err
	}
	return ac, nil
}

/**
 * ArticleListByCat
 * @Description: 首页文章列表
 * @Author: Jazk-Z
 * @param limit
 * @param offset
 * @param cat_id
 * @param keyword
 * @return []map[string]interface{}
 * @return int64
 */
func ArticleListByCat(limit, offset int, filter map[string]interface{}) ([]map[string]interface{}, int64) {
	var list []map[string]interface{}
	sel := db.Mysql.Table("blog_article as a")
	keyword, ok := filter["keyword"]
	if ok && keyword != "" {
		ids, err := db.SearchKeyword(keyword.(string), utils.ES_ARTILCE_INDEX)
		if err != nil {
			return list, 0
		}
		sel.Where("a.id in (?)", ids)
	}

	actionType, ok := filter["action_type"]
	if ok && actionType.(int) == 0 {
		sel.Where("a.is_del = ? and a.is_show = ?", 0, 1)

		cat_id, ok := filter["cat_id"]
		if ok && cat_id.(int) > 0 {
			var cat_info Category
			db.Mysql.Model(&Category{}).Where("id", cat_id).Scan(&cat_info)
			if cat_info.ParentId == 0 {
				var cat_ids []int
				db.Mysql.Model(&Category{}).Where("parent_id", cat_id).Select("id").Scan(&cat_ids)
				sel.Where("a.cat_id in (?)", cat_ids)
			} else {
				sel.Where("a.cat_id", cat_id)
			}
		}

		label_id, ok := filter["label_id"]
		if ok && label_id.(int) > 0 {
			sel.Where("a.label_id", label_id)
		}
	}
	var c int64
	sel.Count(&c)
	sel.Joins("left join blog_category as c on a.cat_id = c.id")
	sel.Select("a.*, c.cat_name").Limit(limit)
	sel.Order("a.add_time desc").Offset(offset).Scan(&list)
	return list, c
}

/**
 * ArticleDetailById
 * @Description: 通过id获取文章详情
 * @Author: Jazk-Z
 * @param id
 * @return map[string]interface{}
 * @return int64
 */
func ArticleDetailById(id string) (map[string]interface{}, error) {
	var c int64
	var ad map[string]interface{}

	err := db.Mysql.Model(&Article{}).Where("id", id).Count(&c).Error
	if c == 0 {
		return ad, err
	}
	sel := db.Mysql.Table("blog_article as a").
		Joins("left join blog_category as c on a.cat_id=c.id").
		Joins("left join blog_label as l on a.label_id=l.id").
		Where("a.is_del = ? and a.is_show =? and a.id = ?", 0, 1, id).
		Select("a.*, c.cat_name, l.label_name").
		Scan(&ad).Error
	return ad, sel
}
