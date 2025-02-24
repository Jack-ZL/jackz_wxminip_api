package params

type AdminRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Captcha  string `json:"captcha"`
}

type AdminUserInfo struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Captcha  string `json:"captcha"`
}

type AdminUserInfoWithSkill struct {
	Birthday          string   `json:"birthday"`
	Birthplace        string   `json:"birthplace"`
	CreatedAt         string   `json:"created_at"`
	UpdatedAt         string   `json:"updated_at"`
	Education         string   `json:"education"`
	Email             string   `json:"email"`
	Gender            int      `json:"gender"`
	Id                int64    `json:"id"`
	LanguageAbilities string   `json:"language_abilities"`
	Major             string   `json:"major"`
	Mobile            string   `json:"mobile"`
	Name              string   `json:"name"`
	School            string   `json:"school"`
	SkillTags         []string `json:"skill_tags"`
	Skills            []string `json:"skills"`
}

type KeyValue struct {
	Key   string      `json:"key"`
	Value interface{} `json:"value"`
}

type AdminUserProject struct {
	Id              int64    `json:"id"`
	CreatedAt       string   `json:"created_at"`
	UpdatedAt       string   `json:"updated_at"`
	ProjectName     string   `json:"project_name"`
	FromCompany     int64    `json:"from_company"`
	FromCompanyName string   `json:"from_company_name"`
	ProjectUrl      string   `json:"project_url"`
	StartTime       string   `json:"start_time"`
	EndTime         string   `json:"end_time"`
	ProjectDesc     string   `json:"project_desc"`
	WorkContent     []string `json:"work_content"`
}
type AdminUserProjectRsp struct {
	List  []*AdminUserProject `json:"list"`
	Total int64               `json:"total"`
}
