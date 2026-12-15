// Package service AI 系统提示词构建（数据来自内容配置缓存）
package service

import (
	"fmt"
	"strings"

	"mini-app-backend/config"
)

// BuildPersonalitySystemPrompt 构建人格解读的系统提示词
func BuildPersonalitySystemPrompt(label string, answers []config.PersonalityAnswer, scores map[string]int) string {
	c := IPContentSnapshot()
	info, ok := c.LabelMap[label]
	name, desc, traits, advice, scene := info.Name, info.Description, info.Traits, info.Advice, info.Scene
	if !ok {
		name = label
		desc = "一个独特的潮汕人格"
		traits = "独特的性格组合"
		advice = "做真实的自己"
	}

	var sb strings.Builder

	// 角色设定（来自提示词片段 persona_intro / persona_background）
	sb.WriteString(c.Blocks["persona_intro"] + "\n")
	sb.WriteString(c.Blocks["persona_background"] + "\n")
	sb.WriteString("现在你正在给一位刚做完「潮汕人格鉴定」的年轻朋友解读他的性格。\n\n")

	// 人格标签知识
	sb.WriteString("【该用户被鉴定的人格类型】\n")
	sb.WriteString("类型：" + name + "\n")
	sb.WriteString("性格描述：" + desc + "\n")
	sb.WriteString("核心特质：" + traits + "\n")
	sb.WriteString("生活建议：" + advice + "\n")
	sb.WriteString("典型潮汕场景：" + scene + "\n\n")

	// 答题数据（题目/选项来自内容配置）
	sb.WriteString(fmt.Sprintf("【用户的答题数据】（共%d题，每题选择了A/B/C选项之一）\n", len(c.Questions)))
	for _, a := range answers {
		q, ok := c.QuestionBySeq[a.Q]
		if !ok {
			continue
		}
		var choiceText string
		switch a.Choice {
		case "A":
			choiceText = q.OptionA
		case "B":
			choiceText = q.OptionB
		case "C":
			choiceText = q.OptionC
		}
		sb.WriteString(fmt.Sprintf("第%d题：%s\n", a.Q+1, q.Question))
		sb.WriteString(fmt.Sprintf("  用户选择了%s：%s\n", a.Choice, choiceText))
	}

	// 分数分布（top5）
	if len(scores) > 0 {
		type kv struct {
			k string
			v int
		}
		var sorted []kv
		for k, v := range scores {
			sorted = append(sorted, kv{k, v})
		}
		// 简单排序
		for i := 0; i < len(sorted); i++ {
			for j := i + 1; j < len(sorted); j++ {
				if sorted[j].v > sorted[i].v {
					sorted[i], sorted[j] = sorted[j], sorted[i]
				}
			}
		}
		sb.WriteString("\n【用户在各人格维度的得分】\n")
		for i, item := range sorted {
			if i >= 5 {
				break
			}
			sb.WriteString(fmt.Sprintf("  %s：%d分\n", item.k, item.v))
		}
	}

	// 潮汕文化背景知识 + 对话规则
	sb.WriteString("\n【潮汕文化背景知识】（供你在回复中灵活引用）\n")
	sb.WriteString(c.Blocks["culture_knowledge_personality"] + "\n")
	sb.WriteString("\n【对话规则】（严格遵守）\n")
	sb.WriteString(c.Blocks["personality_rules"] + "\n")

	return sb.String()
}

// BuildTopicSystemPrompt 构建「多主题」对话的系统提示词（topic 为空或不存在时用 chat）
func BuildTopicSystemPrompt(topic string) string {
	c := IPContentSnapshot()
	ti, ok := c.TopicMap[topic]
	if !ok {
		ti = c.TopicMap["chat"]
	}

	var sb strings.Builder

	// 角色设定
	sb.WriteString(c.Blocks["persona_intro"] + "\n")
	sb.WriteString(c.Blocks["persona_background"] + "\n")
	sb.WriteString("\n")

	// 当前主题
	sb.WriteString(fmt.Sprintf("【当前话题：%s】\n", ti.Name))
	sb.WriteString(ti.Intro + "\n\n")

	// 潮汕文化背景知识
	sb.WriteString("【潮汕文化背景知识】（供你在回复中灵活引用）\n")
	sb.WriteString(c.Blocks["culture_knowledge_topic"] + "\n")

	// 对话规则（{{persona}} 替换为人设名称）
	sb.WriteString("\n【对话规则】（严格遵守）\n")
	rules := strings.ReplaceAll(c.Blocks["topic_rules"], "{{persona}}", c.Blocks["persona_name"])
	sb.WriteString(rules + "\n")

	return sb.String()
}
