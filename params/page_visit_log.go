package params

type PageVisitLog struct {
	Id         int64  `json:"id"`
	CreatedAt  int64  `json:"created_at"`
	UpdatedAt  int64  `json:"updated_at"`
	Ip         string `json:"ip"`
	Ip2int     uint64 `json:"ip2int"`
	Location   string `json:"location"`
	Client     string `json:"client"`
	VisitTimes int64  `json:"visit_times"`
	Page       string `json:"page"`
	Log        string `json:"log"`
	LatelyTime int64  `json:"lately_time"`
}

type PageVisitLOgListResponse struct {
	List  []*PageVisitLog `json:"list"`
	Total int64           `json:"total"`
}
