package handler

import (
	"blog_api/db"
	"blog_api/params"
	"blog_api/store"
	"blog_api/utils"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/keemi-zhou/validation"
	"strconv"
	"strings"
	"time"
)

type AdminService struct {
	BaseService
}

/**
 * AdminUserLogin
 * Author: Jazk-Z
 * @Description: 后台登录接口
 * @param c
 */
func (u AdminService) AdminUserLogin(c *gin.Context) {
	req := &params.AdminRequest{}
	err := c.BindJSON(req)

	username := strings.TrimSpace(req.Username)
	password := strings.TrimSpace(req.Password)
	valid := validation.Validation{}
	valid.Required(strings.TrimSpace(req.Username), "用户名不能为空")
	valid.Required(strings.TrimSpace(req.Password), "密码不能为空")
	if valid.HasErrors() {
		for _, err := range valid.Errors {
			u.error(c, err.Key, "")
			return
		}
	}
	aStore := &store.Admin{}
	auinfo, err := aStore.AdminUserInfoByValue(username)
	if err != nil {
		u.error(c, "管理不存在", "")
		return
	}

	pwdtmp := utils.DoubleStrMerge(password, auinfo.Salt)
	passwordEncrypt := utils.Md5Encrypt(pwdtmp)
	fmt.Println(passwordEncrypt)
	fmt.Println("====", auinfo)
	if passwordEncrypt == auinfo.Password {
		token := utils.Md5Encrypt(strconv.FormatInt(auinfo.Id, 10))
		db.RedisSet(token, auinfo.Id, utils.TOKEN_VALID_TIME)
		u.success(c, "登录成功", gin.H{
			"au":    auinfo.Username,
			"token": token,
			"id":    auinfo.Id,
		})
		return
	}
	u.error(c, "用户名或密码错误", "")
	return
}

/**
 * AdminDataPanel
 * @Description: 后台首页数据面板
 * @Author: Jazk-Z
 * @receiver u
 * @param c
 */
func (u AdminService) AdminDataPanel(c *gin.Context) {
	aStore := &store.Admin{}
	mysqlVersion, err := aStore.GetMysqlVersion()
	if err != nil {
		u.error(c, "数据库版本获取失败", "")
		return
	}
	data_panel := map[string]interface{}{
		"date":   time.Now().Format(utils.TIME_FORMAT_Y_M_D),
		"go":     "1.22.6",
		"sql":    "MySQL " + mysqlVersion,
		"server": "Nginx 1.24.0",
		"system": "Ubuntu 20.04.6 LTS",
		"redis":  "7.2.4",
		"vue":    "2.5.2",
		"iview":  "4.0.0",
	}
	u.success(c, "success", data_panel)
	return
}

/**
 * AdminLogout
 * @Description: 后台退出登录
 * @Author: Jazk-Z
 * @receiver u
 * @param c
 */
func (u AdminService) AdminLogout(c *gin.Context) {
	auid, exists := c.Get("auid")
	if !exists {
		u.error(c, "token error", "")
		return
	}
	token := utils.Md5Encrypt(fmt.Sprintf("%v", auid))
	res, err := db.RedisDel(token)
	if err != nil || res <= 0 {
		u.error(c, "logout failed", "")
		return
	}

	c.Set("auid", 0)

	u.success(c, "success_logout", "")
	return
}

/**
 * AdminLoginPwdEdit
 * @Description: 管理后台用户密码重置
 * @Author: Jazk-Z
 * @receiver u
 * @param c
 */
func (u AdminService) AdminLoginPwdEdit(c *gin.Context) {
	new_password := strings.TrimSpace(c.Query("new_password"))
	confirm_password := strings.TrimSpace(c.Query("confirm_password"))
	login_user := strings.TrimSpace(c.Query("login_user"))
	old_password := strings.TrimSpace(c.Query("old_password"))

	valid := validation.Validation{}
	valid.Required(new_password, "新密码不能为空")
	valid.Required(confirm_password, "确认密码不能为空")
	valid.Required(login_user, "当前登录用户不能为空")
	valid.Required(old_password, "旧密码不能为空")
	if valid.HasErrors() {
		for _, err := range valid.Errors {
			u.error(c, err.Key, "")
			return
		}
	}

	if new_password != confirm_password {
		u.error(c, "两次密码输入不一致", "")
		return
	}

	where := fmt.Sprintf("username = '%s'", login_user)
	auinfo, err := store.AdminUserInfo(where)
	if err != nil {
		u.error(c, "该登录用户不存在", "")
		return
	}

	pwdtmp := utils.DoubleStrMerge(old_password, auinfo.Salt)
	passwordEncrypt := utils.Md5Encrypt(pwdtmp)
	if passwordEncrypt != auinfo.Password {
		u.error(c, "旧密码错误", "")
		return
	}

	new_salt := utils.GetRandomString(8)
	new_pwdtmp := utils.DoubleStrMerge(new_password, new_salt)
	new_passwordEncrypt := utils.Md5Encrypt(new_pwdtmp)
	data := make(map[string]interface{})
	data["password"] = new_passwordEncrypt
	data["salt"] = new_salt
	data["update_time"] = time.Now().Unix()
	auid, has := c.Get("auid")
	upd_where := ""
	if has {
		upd_where = fmt.Sprintf("id = %v and username = '%v'", auid, login_user)
	} else {
		upd_where = fmt.Sprintf("username = '%v'", login_user)
	}
	res := store.AdminUserUpdate(data, upd_where)
	if res == nil {
		u.success(c, "密码重置成功", "")
		return
	}
	u.error(c, "密码重置失败", "")
	return
}

func (a AdminService) AdminInfo(c *gin.Context) {
	aS := &store.Admin{}
	info, err := store.AdminUserInfo("mobile = 15738869736")
	if err != nil {
		a.error(c, "数据获取失败", "")
		return
	}
	if info == nil {
		a.error(c, "数据获取失败", "")
		return
	}
	infoP := info.ConvertToRsp()
	devTree := []string{}
	if info.SkillTag != "" {
		devTree = strings.Split(info.SkillTag, ",")
	}
	userInfo := formatUserInfo(infoP)
	userInfo["dev_tree"] = devTree

	skill, err := aS.AdminUserSkill(info.Id)
	if err != nil {
		a.error(c, "数据获取失败", "")
		return
	}
	skillListDesc := []string{}
	if len(skill) != 0 {
		for _, v := range skill {
			skillListDesc = append(skillListDesc, v.Desc)
		}
	}
	userInfo["skill_list_desc"] = skillListDesc
	a.success(c, "success", userInfo)
	return
}

func formatUserInfo(d any) map[string]interface{} {
	var res map[string]interface{}

	structMap, err := json.Marshal(d)
	if err != nil {
		return nil
	}

	json.Unmarshal(structMap, &res)

	mapBaseInfoKey := map[string]string{
		"birthday": "出生年月",
		"email":    "邮箱",
		"name":     "姓名",
		"mobile":   "联系方式",
		//"birthplace": "籍贯",
		//"gender":     "性别",
	}

	mapBaseInfoEducationKey := map[string]string{
		//"language_abilities": "语言能力",
		"major":     "所学专业",
		"education": "学历",
		"school":    "毕业院校",
	}

	baseInfo := []*params.KeyValue{}
	baseInfoEducation := []*params.KeyValue{}
	for k, v := range res {
		if key, ok := mapBaseInfoKey[k]; ok {
			baseInfo = append(baseInfo, &params.KeyValue{
				Key:   key,
				Value: v,
			})
		}

		if key, ok := mapBaseInfoEducationKey[k]; ok {
			baseInfoEducation = append(baseInfoEducation, &params.KeyValue{
				Key:   key,
				Value: v,
			})
		}
	}
	return map[string]interface{}{
		"base_info":           baseInfo,
		"base_info_education": baseInfoEducation,
	}
}

func (a AdminService) AdminUserProject(c *gin.Context) {
	filter, limit, offset, err := utils.GetFilterAndLimitOffset(c)
	if err != nil {
		a.error(c, "参数解析失败", err.Error())
		return
	}

	typeAny, ok := filter["type"]
	if !ok {
		typeAny = 1
	} else {
		delete(filter, "type")
	}

	b := &store.Project{}
	list, cnt, err := b.List(limit, offset, filter)
	if err != nil {
		a.error(c, "数据获取失败", err.Error())
		return
	}
	relationIds := []int64{}
	for _, v := range list {
		relationIds = append(relationIds, v.Id)
	}

	typeInt, _ := strconv.Atoi(typeAny.(string))
	s := &store.Skill{}
	skills, err := s.GetSkillByRelationIds(relationIds, typeInt)
	if err != nil {
		a.error(c, "数据获取失败", err.Error())
		return
	}
	skillRelationIdMap := map[int64][]string{}
	for _, v := range skills {
		skillRelationIdMap[v.RelationId] = append(skillRelationIdMap[v.RelationId], v.Desc)
	}

	rsp := []*params.AdminUserProject{}
	for _, v := range list {
		workContent := skillRelationIdMap[v.Id]
		rsp = append(rsp, v.ConvertToRsp(workContent))
	}
	resp := params.AdminUserProjectRsp{
		List:  rsp,
		Total: cnt,
	}
	a.success(c, "success", resp)
	return
}

func (a AdminService) MySelfInfo(c *gin.Context) {
	aS := &store.Admin{}
	info, err := store.AdminUserInfo("mobile = 15738869736")
	if err != nil {
		a.error(c, "数据获取失败", "")
		return
	}
	if info == nil {
		a.error(c, "数据获取失败", "")
		return
	}
	infoP := info.ConvertToRsp()
	devTree := []string{}
	if info.SkillTag != "" {
		devTree = strings.Split(info.SkillTag, ",")
	}
	infoPJson, err := json.Marshal(infoP)

	userInfo := map[string]interface{}{}
	json.Unmarshal(infoPJson, &userInfo)
	userInfo["dev_tree"] = devTree

	skill, err := aS.AdminUserSkill(info.Id)
	if err != nil {
		a.error(c, "数据获取失败", "")
		return
	}
	skillListDesc := []string{}
	if len(skill) != 0 {
		for _, v := range skill {
			skillListDesc = append(skillListDesc, v.Desc)
		}
	}
	userInfo["skill_list_desc"] = skillListDesc
	a.success(c, "success", userInfo)
	return
}
