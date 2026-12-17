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

// BuildMediaInsightInstruction 针对「图片取字 / 语音转写」追加的来源说明与回复要求：
// 让模型先判断这段识别内容大概是什么，再结合当前话题给出建议或反问。
// source 为 "image"（图片取字）/ "voice"（语音转写）；其他值返回空串（不追加）。
func BuildMediaInsightInstruction(source string) string {
	var what string
	switch source {
	case "image":
		what = "用户刚发来一张图片，紧随其后的这条用户消息是系统从图片中提取出的文字（可能存在识别误差）。"
	case "voice":
		what = "用户刚发来一段语音，紧随其后的这条用户消息是系统对语音的转写文字（可能存在同音字或断句误差）。"
	default:
		return ""
	}
	return what + "\n" +
		"请先根据这段内容判断它大概是什么（例如歌词、菜单菜名、店招招牌、聊天记录、票据、文章片段等），用一句话点出；\n" +
		"再结合【当前话题】给出贴合的建议，或提出一个能引导用户继续聊下去的问题。\n" +
		"要求：口语化、简短，符合人设语气；不要逐字复述识别内容，也不要点破这是系统提取的文字。\n"
}
