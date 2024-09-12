package params

type BookListResponse struct {
	List  []*BookItem `json:"list"`
	Total int64       `json:"total"`
	Url   string      `json:"url"`
}

type BookItem struct {
	Author    string `json:"author"`
	CoverImg  string `json:"cover_img"`
	CreatedAt int64  `json:"created_at"`
	Evaluate  string `json:"evaluate"`
	Id        int64  `json:"id"`
	IsRead    int    `json:"is_read"`
	IsShow    int    `json:"is_show"`
	LabelId   int64  `json:"label_id"`
	LabelName string `json:"label_name"`
	Name      string `json:"name"`
	UpdatedAt int64  `json:"updated_at"`
}
