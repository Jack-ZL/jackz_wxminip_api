package db

import (
	"blog_api/conf"
	"fmt"
	"github.com/go-redis/redis"
	"strconv"
	"time"
)

var Redis *redis.Client

func init() {
	redis_database, _ := strconv.Atoi(conf.REDIS_DATABASE)
	Redis = redis.NewClient(&redis.Options{
		Addr:     conf.REDIS_HOST,
		Password: conf.REDIS_AUTH,
		DB:       redis_database,
	})
}

func RedisSetInt(key string, value int, expire int) {
	res := Redis.Set(conf.REDIS_PREFIX+key, value, time.Duration(expire)*time.Second)
	fmt.Println("res", res)
}

func RedisGetInt(key string) (uint, error) {
	res, err := Redis.Get(conf.REDIS_PREFIX + key).Int64()
	if err == nil {
		return uint(res), err
	}
	return 0, err
}


func RedisSetStr(key string, value string, expire int) {
	res := Redis.Set(conf.REDIS_PREFIX+key, value, time.Duration(expire)*time.Second)
	fmt.Println("res", res)
}
func RedisGetStr(key string) (string, error) {
	res := Redis.Get(conf.REDIS_PREFIX + key).Val()
	return res, nil
}


func RedisTtl(key string) (time.Duration, error) {
	res := Redis.TTL(conf.REDIS_PREFIX+key).Val() / 1000000000
	return res, nil
}