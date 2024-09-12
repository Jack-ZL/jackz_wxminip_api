package handler

import (
	"blog_api/params"
	"blog_api/store"
	"blog_api/utils"
	"github.com/gin-gonic/gin"
)

type WorkExperienceService struct {
	BaseService
}

func (w WorkExperienceService) List(c *gin.Context) {
	filter, limit, offset, err := utils.GetFilterAndLimitOffset(c)
	if err != nil {
		w.error(c, "get data error")
		return
	}

	we := &store.WorkExperience{}
	list, cnt, err := we.List(limit, offset, filter)
	if err != nil {
		w.error(c, "get data error")
		return
	}

	relationIds := []int64{}
	for _, v := range list {
		relationIds = append(relationIds, v.Id)
	}

	s := &store.Skill{}
	skills, err := s.GetSkillByRelationIds(relationIds, 3)
	if err != nil {
		w.error(c, "数据获取失败", err.Error())
		return
	}
	skillRelationIdMap := map[int64][]string{}
	for _, v := range skills {
		skillRelationIdMap[v.RelationId] = append(skillRelationIdMap[v.RelationId], v.Desc)
	}

	data := []*params.WorkExperienceItem{}
	for _, v := range list {
		positionDesc := skillRelationIdMap[v.Id]
		data = append(data, v.ConvertToRsp(positionDesc))
	}
	rsp := &params.WeRsp{
		List:  data,
		Total: cnt,
	}
	w.success(c, "success", rsp)
	return
}
