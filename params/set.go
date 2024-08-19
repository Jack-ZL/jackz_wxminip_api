package params

type Set struct {
	Id        int64  `json:"id"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
	Key       string `json:"key"`
	Value     string `json:"value"`
	Status    int    `json:"status"`
	Remark    string `json:"remark"`
}

type SetListResponse struct {
	List  []*Set `json:"list"`
	Total int64  `json:"total"`
}

type SetEditRequest struct {
	Id      int64    `json:"id"`
	Key     string   `json:"key"`
	Value   string   `json:"value"`
	Status  int      `json:"status"`
	Remark  string   `json:"remark"`
	Updates []string `json:"updates"`
}
