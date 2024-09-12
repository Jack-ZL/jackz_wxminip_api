package params

type LabelListResponse struct {
	List  []*LabelItem `json:"list"`
	Total int64        `json:"total"`
}

type LabelItem struct {
	CreatedAt int64  `json:"created_at"`
	Id        int64  `json:"id"`
	IsShow    int    `json:"is_show"`
	LabelName string `json:"label_name"`
	Order     int    `json:"order"`
	UpdatedAt int64  `json:"updated_at"`
}
