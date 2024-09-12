package params

type PowerListResponse struct {
	List  interface{} `json:"list"`
	Total int64       `json:"total"`
	Url   string      `json:"url"`
}

type PowerTree struct {
	Id        int64        `json:"id"`
	CreatedAt int64        `json:"created_at"`
	UpdatedAt int64        `json:"updated_at"`
	Level     int          `json:"level"`
	ParentId  int64        `json:"parent_id"`
	Icon      string       `json:"icon"`
	Name      string       `json:"name"`
	Path      string       `json:"path"`
	Desc      string       `json:"desc"`
	Order     int          `json:"order"`
	IsShow    int          `son:"is_show"`
	Children  []*PowerTree `json:"children"`
}

type PowerPostRequest struct {
	Id       int64  `json:"id"`
	Level    string `json:"level"`
	ParentId int64  `json:"parent_id"`
	Icon     string `json:"icon"`
	Name     string `json:"name"`
	Path     string `json:"path"`
	Desc     string `json:"desc"`
	Order    int    `json:"order"`
	IsShow   int    `json:"is_show"`
}
