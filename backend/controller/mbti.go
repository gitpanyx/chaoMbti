// Package controller 潮汕人格测评：后端计分（单一数据源）
package controller

import (
	"net/http"
	"sort"

	"mini-app-backend/config"

	"github.com/gin-gonic/gin"
)

// rankItem 单个标签的得分明细
type rankItem struct {
	Type  string `json:"type"`  // 标签key
	Name  string `json:"name"`  // 展示名称
	Score int    `json:"score"` // 得分
}

// ScoreMBTI 潮汕人格测评计分
// 入参：{"answers":[{"q":0,"choice":"A"}, ...]}
// 出参：{type, type_name, scores, scoreDetails, desc, scene}
// 计分权重：ScoreTypeMap(+3) / ScoreSecondaryMap(+1) / ScoreTertiaryMap(+1)，与前端离线兜底保持一致。
func ScoreMBTI(c *gin.Context) {
	var req struct {
		Answers []config.PersonalityAnswer `json:"answers"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}

	// 初始化全部标签得分为 0
	scores := make(map[string]int, len(config.AllPersonalityLabels))
	for k := range config.AllPersonalityLabels {
		scores[k] = 0
	}

	// 累加主/次/次次权重
	for _, a := range req.Answers {
		if m, ok := config.ScoreTypeMap[a.Q]; ok {
			if t := m[a.Choice]; t != "" {
				scores[t] += 3
			}
		}
		if m, ok := config.ScoreSecondaryMap[a.Q]; ok {
			if t := m[a.Choice]; t != "" {
				scores[t] += 1
			}
		}
		if m, ok := config.ScoreTertiaryMap[a.Q]; ok {
			if t := m[a.Choice]; t != "" {
				scores[t] += 1
			}
		}
	}

	// 按 LabelOrder 顺序汇总得分>0 的标签，保证同分时输出稳定
	ranked := make([]rankItem, 0, len(config.LabelOrder))
	for _, k := range config.LabelOrder {
		if v := scores[k]; v > 0 {
			ranked = append(ranked, rankItem{
				Type:  k,
				Name:  config.ShortLabelName(config.AllPersonalityLabels[k].Name, k),
				Score: v,
			})
		}
	}
	sort.SliceStable(ranked, func(i, j int) bool { return ranked[i].Score > ranked[j].Score })

	best := ""
	if len(ranked) > 0 {
		best = ranked[0].Type
	}
	info := config.AllPersonalityLabels[best]

	// 取前 5 名作为「性格成分」
	details := ranked
	if len(details) > 5 {
		details = details[:5]
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"type":         best,
		"type_name":    config.ShortLabelName(info.Name, best),
		"scores":       scores,
		"scoreDetails": details,
		"desc":         info.Desc,
		"scene":        info.Scene,
	}})
}
