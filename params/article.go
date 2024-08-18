package params

type ArticleListResponse struct {
	List  interface{} `json:"list"`
	Total int64       `json:"total"`
	Url   string      `json:"url"`
}
