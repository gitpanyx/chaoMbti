// Package model AI 评测（harness）模型定义：用例 / 跑批 / 单用例结果
package model

import "time"

// EvalCase 评测用例：一条待评测的输入 + 规则期望 + 可选参考答案
type EvalCase struct {
	ID             uint      `gorm:"primarykey" json:"id"`
	Name           string    `gorm:"size:128" json:"name"`             // 用例名称
	Scene          string    `gorm:"size:32;index" json:"scene"`       // 生成场景：chat / personality_topic / personality_label
	Topic          string    `gorm:"size:64" json:"topic"`             // 话题 key（话题场景）
	Label          string    `gorm:"size:32" json:"label"`             // 人格标签 key（人格解读场景）
	Input          string    `gorm:"type:text" json:"input"`           // 用户输入
	ExpectKeywords string    `gorm:"type:text" json:"expect_keywords"` // 期望关键词（逗号分隔，需全部命中）
	ForbidKeywords string    `gorm:"type:text" json:"forbid_keywords"` // 禁止词（逗号分隔，命中即规则失败 + 幻觉线索）
	MinLen         int       `json:"min_len"`                          // 输出最小字符数（0 表示不限）
	MaxLen         int       `json:"max_len"`                          // 输出最大字符数（0 表示不限）
	ExpectJSON     bool      `json:"expect_json"`                      // 是否要求输出为合法 JSON
	RefAnswer      string    `gorm:"type:text" json:"ref_answer"`      // 参考答案（供 LLM 裁判对比）
	Enabled        bool      `gorm:"default:true" json:"enabled"`      // 是否参与跑批
	Sort           int       `json:"sort"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// EvalBatch 一次评测跑批的汇总结果
type EvalBatch struct {
	ID                uint       `gorm:"primarykey" json:"id"`
	Status            string     `gorm:"size:16;index" json:"status"` // running / done / failed
	Note              string     `gorm:"size:255" json:"note"`        // 备注 / 失败信息
	TotalCases        int        `json:"total_cases"`                 // 本轮用例总数 N
	RulePassed        int        `json:"rule_passed"`                 // 规则通过数 R
	RuleForbidHits    int        `json:"rule_forbid_hits"`            // 规则命中禁止词（确定性幻觉线索）数
	JudgeSampled      int        `json:"judge_sampled"`               // 实际送裁判条数 s
	JudgePassed       int        `json:"judge_passed"`                // 抽样中裁判通过数 p
	JudgeHallucinated int        `json:"judge_hallucinated"`          // 抽样中裁判判定幻觉数 hh
	SampleRatio       float64    `json:"sample_ratio"`                // 实际抽样比例 s/R
	SampleSeed        int64      `json:"sample_seed"`                 // 抽样随机种子（可复现）
	Accuracy          float64    `json:"accuracy"`                    // 综合正确率（%，全量无偏插补）
	HallucinationRate float64    `json:"hallucination_rate"`          // 综合幻觉率（%，全量无偏插补）
	GenCostYuan       float64    `json:"gen_cost_yuan"`               // 生成侧花费（元）
	JudgeCostYuan     float64    `json:"judge_cost_yuan"`             // 裁判侧花费（元）
	Model             string     `gorm:"size:64" json:"model"`        // 生成模型
	JudgeModel        string     `gorm:"size:64" json:"judge_model"`  // 裁判模型
	DurationMs        int64      `json:"duration_ms"`                 // 跑批耗时（毫秒）
	CreatedAt         time.Time  `gorm:"index" json:"created_at"`
	FinishedAt        *time.Time `json:"finished_at"`
}

// EvalCaseResult 单个用例在某次跑批中的结果
type EvalCaseResult struct {
	ID                  uint      `gorm:"primarykey" json:"id"`
	BatchID             uint      `gorm:"index" json:"batch_id"`
	CaseID              uint      `gorm:"index" json:"case_id"`
	CaseName            string    `gorm:"size:128" json:"case_name"`
	Scene               string    `gorm:"size:32" json:"scene"`
	Input               string    `gorm:"type:text" json:"input"`
	GenRequest          string    `gorm:"type:text" json:"gen_request"` // 生成请求：实际发给生成模型的 messages（system + user）
	Output              string    `gorm:"type:text" json:"output"`      // 生成模型输出
	RulePassed          bool      `json:"rule_passed"`
	RuleReason          string    `gorm:"size:255" json:"rule_reason"`
	ForbidHit           bool      `json:"forbid_hit"` // 输出命中禁止词
	Judged              bool      `json:"judged"`     // 是否被抽样送裁判
	JudgeScore          int       `json:"judge_score"`
	JudgeHallucination  bool      `json:"judge_hallucination"`
	JudgePassed         bool      `json:"judge_passed"` // 裁判判定通过（打分达标且非幻觉）
	JudgeReason         string    `gorm:"size:255" json:"judge_reason"`
	JudgeRequest        string    `gorm:"type:text" json:"judge_request"` // 裁判请求：实际发给裁判模型的 messages（仅被抽样条目）
	JudgeRaw            string    `gorm:"type:text" json:"judge_raw"`     // 裁判原始返回：裁判模型返回的 JSON 文本（仅被抽样条目）
	FinalPassed         bool      `json:"final_passed"`                   // 综合是否通过
	GenPromptTokens     int64     `json:"gen_prompt_tokens"`
	GenCompletionTokens int64     `json:"gen_completion_tokens"`
	GenCostYuan         float64   `json:"gen_cost_yuan"`
	ErrMsg              string    `gorm:"size:255" json:"err_msg"` // 生成失败信息
	CreatedAt           time.Time `json:"created_at"`
}
