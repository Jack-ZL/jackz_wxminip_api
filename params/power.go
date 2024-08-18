package params

type PowerListResponse struct {
	List  interface{} `json:"list"`
	Total int64       `json:"total"`
	Url   string      `json:"url"`
}
