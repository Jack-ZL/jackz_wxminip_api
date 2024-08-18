package params

type PvcCheckReq struct {
	T           string `json:"t" required:"y"`
	Ip          string `json:"ip"`
	Location    string `json:"location"`
	BrowserInfo string `json:"browser_info"`
}
