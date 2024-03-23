package db

import (
	"blog_api/conf"
	"context"
	"errors"
	"fmt"
	"github.com/olivere/elastic/v7"
	"log"
	"os"
	"reflect"
)

var client *elastic.Client

type ArticleDoc struct {
	Id  string `json:"id"`
	Doc string `json:"doc"`
}

/**
 * init
 * @Description: 初始化连接es
 * @Author: Jazk-Z
 */
func init() {
	errorlog := log.New(os.Stdout, "api", log.LstdFlags)
	var err error
	client, err = elastic.NewClient(elastic.SetErrorLog(errorlog), elastic.SetURL(conf.ES_HOST))
	if err != nil {
		panic(err)
	}
	info, code, err := client.Ping(conf.ES_HOST).Do(context.Background())
	if err != nil {
		panic(err)
	}
	fmt.Printf("Elasticsearch returned with code %d and version %s\n", code, info.Version.Number)

	esversion, err := client.ElasticsearchVersion(conf.ES_HOST)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Elasticsearch version %s\n", esversion)
}

/**
 * create
 * @Description: 新增或覆盖数据
 * @Author: Jazk-Z
 */
func CreateIndex(data interface{}, id, index string) (string, error) {
	put, err := client.Index().Index(index).Id(id).BodyJson(data).Do(context.Background())
	if err != nil {
		return "", err
	}
	return put.Result, err
}

/**
 * delete
 * @Description: 删除
 * @Author: Jazk-Z
 */
func DeleteIndex(index, id string) (string, error) {
	res, err := client.Delete().Index(index).Id(id).Do(context.Background())
	if err != nil {
		return "", err
	}
	return res.Result, nil
}

/**
 * update
 * @Description: 修改
 * @Author: Jazk-Z
 */
func UpdateIndex(index, id string, data map[string]interface{}) (string, error) {
	res, err := client.Update().Index(index).Id(id).Doc(data).Do(context.Background())
	if err != nil {
		return "", err
	}
	return res.Result, nil
}

/**
 * gets
 * @Description: 查找-通过id查找
 * @Author: Jazk-Z
 */
func FindIndex(id string, index string) bool {
	res, err := client.Get().Index(index).Id(id).Do(context.Background())
	if err != nil {
		fmt.Println(err)
		return false
	}
	if res.Found {
		return res.Found
	}
	return false
}

/**
 * query
 * @Description: 搜索-短语搜索
 * @Author: Jazk-Z
 */
func SearchKeyword(keyword, index string) ([]interface{}, error) {
	matchPhraseQuery := elastic.NewMatchPhraseQuery("doc", keyword)
	res, err := client.Search(index).Query(matchPhraseQuery).Do(context.Background())
	if err != nil {
		return nil, err
	}
	return PrintArtDoc(res), err
}

/**
 * list
 * @Description: 简单分页
 * @Author: Jazk-Z
 * @param size
 * @param page
 */
func List(size, page int, index string) ([]interface{}, error) {
	if size < 0 || page < 1 {
		return nil, errors.New("param error")
	}
	res, err := client.Search(index).Size(size).From((page - 1) * size).Do(context.Background())
	if err != nil {
		return nil, err
	}
	return PrintArtDoc(res), nil
}

/**
 * PrintArtDoc
 * @Description: 打印查询到的ArtDoc
 * @Author: Jazk-Z
 * @param res
 * @param err
 */
func PrintArtDoc(res *elastic.SearchResult) []interface{} {
	var search_res []interface{}
	var doc ArticleDoc
	for _, item := range res.Each(reflect.TypeOf(doc)) { // 从搜索结果中取数据的方法
		t := item.(ArticleDoc)
		search_res = append(search_res, t.Id)
	}
	return search_res
}
