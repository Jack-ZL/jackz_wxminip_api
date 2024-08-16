package db

import (
	"blog_api/conf"
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"log"
	"os"
	"time"
)

type BaseModel struct {
	Id        int64     `sql:"type:bigint(20);primary_key;autoIncrement" json:"id"`
	UpdatedAt time.Time `sql:"type:timestamp;not null;default:current_timestamp on update current_timestamp" json:"updated_at"`
	CreatedAt time.Time `sql:"type:timestamp;not null;default:current_timestamp" json:"created_at"`
}

/*
公共db模型
*/
var Mysql *gorm.DB

/*
 * 自动调用init函数，只会被调用一次
 */
func init() {
	// 启用Logger，设置日志模式
	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer（日志输出的地方，这里是标准输出）
		logger.Config{
			SlowThreshold: time.Second, // 慢 SQL 阈值
			LogLevel:      logger.Info, // Log level（Info级别会打印所有SQL）
			Colorful:      true,        // 彩色打印
		},
	)

	// dsn格式语法：root:123456@tcp(localhost:3306)/tizi365?charset=utf8&parseTime=True&loc=Local
	// 这里使用Sprintf动态拼接dsn参数，因为一般数据库连接参数，我们都是保存在配置文件里面，需要从配置文件加载参数，然后拼接dsn。
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		conf.DB_USER, conf.DB_PASSWORD, conf.DB_HOST, conf.DB_PORT, conf.DB_DATABASE)
	var err error
	// 连接MYSQL, 获得DB类型实例，用于后面的数据库读写操作。
	Mysql, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: newLogger,
	})
	//Mysql, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("connect database faild, error：" + err.Error())
	}
	// 获取通用数据库对象 sql.DB ，然后使用其提供的功能
	sqlDB, _ := Mysql.DB()
	// SetMaxIdleConns 用于设置连接池中空闲连接的最大数量。
	sqlDB.SetMaxIdleConns(10)
	// SetMaxOpenConns 设置打开数据库连接的最大数量。
	sqlDB.SetMaxOpenConns(100)
	// SetConnMaxLifetime 设置了连接可复用的最大时间。
	sqlDB.SetConnMaxLifetime(time.Hour)
}
