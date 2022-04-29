package utils

import (
	"blog_api/conf"
	"crypto/md5"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"math/rand"
	"sort"
	"strings"
	"time"
)

/**
 * GetRandomString
 * @Description: 生成一个随机字符串
 * @Author: Jazk-Z
 * @param l  字符串长度
 * @return string
 */
func GetRandomString(l int) string {
	str := "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	b := []byte(str)
	result := []byte{}
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := 0; i < l; i++ {
		result = append(result, b[r.Intn(len(b))])
	}
	return string(result)
}

/**
 * MakeSignature
 * @Description: 生成签名
 * @Author: Jazk-Z
 * @param timestamp
 * @param nonce
 * @return string
 */
func MakeSignature(timestamp, nonce string) string {
	// 1. 将 plat_token、timestamp、nonce三个参数进行字典序排序
	sl := []string{conf.TOKEN_KEY, timestamp, nonce}
	sort.Strings(sl)
	// 2. 将三个参数字符串拼接成一个字符串进行sha1加密
	s := sha1.New()
	io.WriteString(s, strings.Join(sl, ""))
	return fmt.Sprintf("%x", s.Sum(nil))
}

/**
 * Md5Encrypt
 * @Description: md5加密
 * @Author: Jazk-Z
 * @param str
 * @return string
 */
func Md5Encrypt(str string) string {
	h := md5.New()
	h.Write([]byte(str))
	return hex.EncodeToString(h.Sum(nil))
}
