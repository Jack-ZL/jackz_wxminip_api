package params

type PvcCheckReq struct {
	T           string `json:"t" required:"y"`
	Ip          string `json:"ip"`
	Location    string `json:"location"`
	BrowserInfo string `json:"browser_info"`
}

type PrVisitControl struct {
	Id        int64  `json:"id"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
	RandStr   string `json:"rand_str"`
	ValidTime int64  `json:"valid_time"`
}

type PrVisitControlListResponse struct {
	List  []*PrVisitControl `json:"list"`
	Total int64             `json:"total"`
}

type AddPvcRequest struct {
	ValidDay int    `json:"valid_day"`
	RandStr  string `json:"rand_str"`
}
