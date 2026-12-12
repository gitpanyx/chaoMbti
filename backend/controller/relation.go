// Package controller 人格合盘控制器
package controller

import (
	"math"
	"net/http"

	"github.com/gin-gonic/gin"

	"mini-app-backend/config"
	"mini-app-backend/database"
	"mini-app-backend/model"
)

// labelAxis 每个人格在 4 个维度上的坐标：{金钱(抠↔阔), 表达(内敛↔张扬), 节奏(慢↔急), 心思(直↔深)}
var labelAxis = map[string][4]float64{
	"咸涩佬":  {-2, -1, 0, 1},
	"大奅嘴":  {1, 2, 1, -1},
	"柴浪":   {0, -2, -2, 0},
	"猴囝心性": {0, 1, 2, -1},
	"大细目":  {0, 1, 0, 0},
	"阴心人":  {1, -2, 0, 2},
	"大头好脸": {2, 2, 0, -1},
	"无浪":   {0, -2, -1, -1},
	"经钻仔":  {1, 0, 1, 2},
	"硬虎":   {0, 1, 1, 0},
}

// computeCompatibility 根据两个人格标签计算契合度与潮汕式点评
func computeCompatibility(a, b string) (int, string, string) {
	ax, ok1 := labelAxis[a]
	bx, ok2 := labelAxis[b]
	if !ok1 || !ok2 {
		return 66, "缘分使然", "你俩的关系要靠相处去品，像工夫茶，第一泡未必最香，慢慢来才知道。"
	}

	var d float64
	for i := 0; i < 4; i++ {
		d += (ax[i] - bx[i]) * (ax[i] - bx[i])
	}
	dist := math.Sqrt(d) // 0 ~ 8
	score := int(math.Round(100 - dist*7))
	if score > 99 {
		score = 99
	}
	if score < 40 {
		score = 40
	}

	switch {
	case score >= 85:
		return score, "天生一对 · 胶己人", "你俩简直是茶壶配茶杯，一个眼神就知对方想啥。凑一起做买卖，稳过汕头小公园！"
	case score >= 70:
		return score, "蛮合 · 做阵正好", "你俩合得来，像一壶三杯刚刚好。偶尔呛两句，反而越处越有味。"
	case score >= 55:
		return score, "要磨合 · 慢火慢炖", "你俩像不同火候的茶，得慢慢泡。多包容、少计较，日子就顺。"
	default:
		return score, "水火不容 · 但有戏", "你俩性格差得有点远，像咸撞甜。不过潮汕人讲「打是亲骂是爱」，说不定吵着吵着就分不开。"
	}
}

// CreateRelation 发起一次人格合盘（需登录）
func CreateRelation(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req struct {
		MyLabel      string `json:"my_label" binding:"required"`
		PartnerLabel string `json:"partner_label" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "invalid params: " + err.Error()})
		return
	}

	score, title, comment := computeCompatibility(req.MyLabel, req.PartnerLabel)

	rel := model.Relation{
		UserID:       userID,
		MyLabel:      req.MyLabel,
		PartnerLabel: req.PartnerLabel,
		Score:        score,
		Title:        title,
		Comment:      comment,
	}
	if err := database.DB.Create(&rel).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "save failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "ok",
		"data": gin.H{
			"id":            rel.ID,
			"my_label":      req.MyLabel,
			"my_name":       labelName(req.MyLabel),
			"partner_label": req.PartnerLabel,
			"partner_name":  labelName(req.PartnerLabel),
			"score":         score,
			"title":         title,
			"comment":       comment,
			"created_at":    rel.CreatedAt,
		},
	})
}

// ListRelations 获取当前用户的合盘记录
func ListRelations(c *gin.Context) {
	userID := c.GetUint("user_id")

	var list []model.Relation
	if err := database.DB.Where("user_id = ?", userID).Order("id desc").Limit(50).Find(&list).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "query failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{"list": list}})
}

// GetLabels 返回全部人格标签元信息（供图鉴 / 合盘选择使用）
func GetLabels(c *gin.Context) {
	keys := make([]string, 0, len(config.AllPersonalityLabels))
	for k := range config.AllPersonalityLabels {
		keys = append(keys, k)
	}
	// 固定顺序，保证前端展示稳定
	order := []string{"咸涩佬", "大奅嘴", "柴浪", "猴囝心性", "大细目", "阴心人", "大头好脸", "无浪", "经钻仔", "硬虎"}
	list := make([]gin.H, 0, len(order))
	for _, k := range order {
		info, ok := config.AllPersonalityLabels[k]
		if !ok {
			continue
		}
		list = append(list, gin.H{
			"key":   k,
			"name":  info.Name,
			"desc":  info.Desc,
			"scene": info.Scene,
		})
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{"list": list, "count": len(keys)}})
}

// labelName 返回人格的展示名
func labelName(key string) string {
	if info, ok := config.AllPersonalityLabels[key]; ok {
		return info.Name
	}
	return key
}
