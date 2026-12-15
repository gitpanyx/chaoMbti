// Package service 内容配置的内存缓存（提示词 / 人格标签 / 测评题库 / 话题）
package service

import (
	"log"
	"sync"

	"mini-app-backend/config"
	"mini-app-backend/database"
	"mini-app-backend/model"
)

// IPContent 内容配置的内存快照
type IPContent struct {
	Labels        []model.PersonalityLabel
	LabelMap      map[string]model.PersonalityLabel
	Questions     []model.AssessmentQuestion
	QuestionBySeq map[int]model.AssessmentQuestion
	Topics        []model.IPTopic
	TopicMap      map[string]model.IPTopic
	Blocks        map[string]string
}

var (
	ipMu      sync.RWMutex
	ipContent = defaultIPContent()
)

// defaultIPContent 由硬编码默认值构建快照（DB 不可用或表为空时回退）
func defaultIPContent() IPContent {
	c := IPContent{
		LabelMap:      map[string]model.PersonalityLabel{},
		QuestionBySeq: map[int]model.AssessmentQuestion{},
		TopicMap:      map[string]model.IPTopic{},
		Blocks:        map[string]string{},
	}
	for i, key := range config.LabelOrder {
		info, ok := config.AllPersonalityLabels[key]
		if !ok {
			continue
		}
		l := model.PersonalityLabel{LabelKey: info.Key, Name: info.Name, Description: info.Desc, Scene: info.Scene, Traits: info.Traits, Advice: info.Advice, Sort: i}
		c.Labels = append(c.Labels, l)
		c.LabelMap[l.LabelKey] = l
	}
	for _, s := range config.DefaultQuestions() {
		q := model.AssessmentQuestion{Seq: s.Seq, Question: s.Question, OptionA: s.OptionA, OptionB: s.OptionB, OptionC: s.OptionC}
		c.Questions = append(c.Questions, q)
		c.QuestionBySeq[q.Seq] = q
	}
	for i, t := range config.IP().Topics {
		tp := model.IPTopic{TopicKey: t.Key, Name: t.Name, Description: t.Desc, Intro: t.Intro, Placeholder: t.Placeholder, Greeting: t.Greeting, Sort: i}
		c.Topics = append(c.Topics, tp)
		c.TopicMap[tp.TopicKey] = tp
	}
	for _, b := range config.DefaultPromptBlocks() {
		c.Blocks[b.Key] = b.Content
	}
	return c
}

// LoadIPConfig 从数据库加载内容配置到内存；某类为空时回退默认值，避免半迁移导致行为异常。
func LoadIPConfig() {
	if database.DB == nil {
		return
	}
	c := IPContent{
		LabelMap:      map[string]model.PersonalityLabel{},
		QuestionBySeq: map[int]model.AssessmentQuestion{},
		TopicMap:      map[string]model.IPTopic{},
		Blocks:        map[string]string{},
	}

	var labels []model.PersonalityLabel
	database.DB.Order("sort ASC, id ASC").Find(&labels)
	for _, l := range labels {
		c.Labels = append(c.Labels, l)
		c.LabelMap[l.LabelKey] = l
	}

	var questions []model.AssessmentQuestion
	database.DB.Order("seq ASC").Find(&questions)
	for _, q := range questions {
		c.Questions = append(c.Questions, q)
		c.QuestionBySeq[q.Seq] = q
	}

	var topics []model.IPTopic
	database.DB.Order("sort ASC, id ASC").Find(&topics)
	for _, t := range topics {
		c.Topics = append(c.Topics, t)
		c.TopicMap[t.TopicKey] = t
	}

	var blocks []model.PromptBlock
	database.DB.Find(&blocks)
	for _, b := range blocks {
		c.Blocks[b.BlockKey] = b.Content
	}

	def := defaultIPContent()
	if len(c.Labels) == 0 {
		c.Labels, c.LabelMap = def.Labels, def.LabelMap
	}
	if len(c.Questions) == 0 {
		c.Questions, c.QuestionBySeq = def.Questions, def.QuestionBySeq
	}
	if len(c.Topics) == 0 {
		c.Topics, c.TopicMap = def.Topics, def.TopicMap
	}
	// 提示词片段按 key 逐个兜底：允许只存在部分片段
	for _, b := range config.DefaultPromptBlocks() {
		if _, ok := c.Blocks[b.Key]; !ok {
			c.Blocks[b.Key] = b.Content
		}
	}

	ipMu.Lock()
	ipContent = c
	ipMu.Unlock()
	log.Printf("内容配置已加载：labels=%d questions=%d topics=%d blocks=%d", len(c.Labels), len(c.Questions), len(c.Topics), len(c.Blocks))
}

// ReloadIPConfig 重新加载内容配置（管理端写入后调用）
func ReloadIPConfig() { LoadIPConfig() }

// IPContentSnapshot 返回当前内容配置快照（只读）
func IPContentSnapshot() IPContent {
	ipMu.RLock()
	defer ipMu.RUnlock()
	return ipContent
}
