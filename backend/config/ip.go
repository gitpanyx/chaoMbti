// Package config IP 人设与文案的唯一配置源。
//
// 全站的 IP 内容（人设、话题、界面文案）都集中在同目录的 ip.config.json，
// 本文件负责把它编译进二进制并解析成结构体，供 prompts.go 使用。
// 前端通过 vite 别名 @ip 直接 import 同一个 json，做到「后端/前端同一份配置」。
package config

import (
	_ "embed"
	"encoding/json"
	"log"
)

//go:embed ip.config.json
var ipConfigRaw []byte

// IPPersona IP 人设信息
type IPPersona struct {
	Name         string   `json:"name"`         // IP 名（如「活头仔」）
	Intro        string   `json:"intro"`        // 角色定义句，直接作为 Prompt 首句
	Background   []string `json:"background"`   // 人设补充说明（逐行注入 Prompt）
	ShopName     string   `json:"shopName"`     // 场景名（聊天页标题）
	Slogan       string   `json:"slogan"`       // 场景副标题
	FooterSlogan string   `json:"footerSlogan"` // 页脚标语
	TypingText   string   `json:"typingText"`   // 思考中占位
}

// IPTopic 多主题对话的一个话题
type IPTopic struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Desc        string `json:"desc"`
	Intro       string `json:"intro"`       // 注入 Prompt 的角色/任务设定
	Placeholder string `json:"placeholder"` // 输入框占位
	Greeting    string `json:"greeting"`    // 首次进入的招呼语
}

// IPUICopy 界面通用文案
type IPUICopy struct {
	ChatPlaceholder string `json:"chatPlaceholder"`
	ReadLabel       string `json:"readLabel"`
	LoginSubtitle   string `json:"loginSubtitle"`
	ArchiveSubtitle string `json:"archiveSubtitle"`
	HomeFeatureDesc string `json:"homeFeatureDesc"`
}

// IPConfig IP 配置根结构
type IPConfig struct {
	Persona IPPersona `json:"persona"`
	UI      IPUICopy  `json:"ui"`
	Topics  []IPTopic `json:"topics"`
}

// ipCfg 解析后的全局配置，包初始化时加载一次
var ipCfg = mustLoadIPConfig()

func mustLoadIPConfig() IPConfig {
	var c IPConfig
	if err := json.Unmarshal(ipConfigRaw, &c); err != nil {
		log.Fatalf("解析 ip.config.json 失败：%v", err)
	}
	return c
}

// IP 返回 IP 配置（只读）
func IP() IPConfig {
	return ipCfg
}
