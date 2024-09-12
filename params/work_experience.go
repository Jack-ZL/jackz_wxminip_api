package params

type WeRsp struct {
	List  []*WorkExperienceItem `json:"list"`
	Total int64                 `json:"total"`
}

type WorkExperienceItem struct {
	Id           int64    `json:"id"`
	Company      string   `json:"company"`
	CompanyType  string   `json:"company_type"`
	StartTime    string   `json:"start_time"`
	EndTime      string   `json:"end_time"`
	PositionHeld string   `json:"position_held"`
	Location     string   `json:"location"`
	ComDesc      string   `json:"com_desc"`
	PositionDesc []string `json:"position_desc"`
}
