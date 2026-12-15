// Package service AI 评测（harness）：用例跑批、规则断言、抽样 LLM 裁判与全量无偏插补
package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"mini-app-backend/config"
	"mini-app-backend/database"
	"mini-app-backend/model"
)

// 跑批状态
const (
	EvalStatusRunning = "running"
	EvalStatusDone    = "done"
	EvalStatusFailed  = "failed"
)

// 送裁判时的截断长度（省 token）
const (
	evalInputTruncate  = 300
	evalRefTruncate    = 300
	evalOutputTruncate = 800
)

// evalJudgePassScore 裁判打分达到该值且未判幻觉才算通过
const evalJudgePassScore = 60

// evalRunMu 串行化跑批，避免并发跑批互相挤占 API 配额与产生难解释的成本
var evalRunMu sync.Mutex

// EvalDailySpent 返回当日（自然日 0 点起）已发生的评测花费合计（生成 + 裁判，单位：元）
func EvalDailySpent() float64 {
	if database.DB == nil {
		return 0
	}
	now := time.Now()
	midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	var agg struct {
		Total float64 `json:"total"`
	}
	database.DB.Model(&model.EvalBatch{}).
		Where("created_at >= ?", midnight).
		Select("COALESCE(SUM(gen_cost_yuan + judge_cost_yuan), 0) AS total").
		Scan(&agg)
	return math.Round(agg.Total*1e6) / 1e6
}

// EvalDailyCostLimit 返回当日评测花费上限（元）；<=0 表示不限制
func EvalDailyCostLimit() float64 {
	return config.Load().AI.EvalDailyCostLimit
}

// EvalBudgetExceeded 判断当日花费是否已达上限（达到即视为超限，停止抽样跑批）
func EvalBudgetExceeded() bool {
	limit := EvalDailyCostLimit()
	if limit <= 0 {
		return false
	}
	return EvalDailySpent() >= limit
}

// evalMsg Chat Completions 单条消息
type evalMsg struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// evalChatReq Chat Completions 请求体（非流式）
type evalChatReq struct {
	Model     string        `json:"model"`
	Messages  []evalMsg     `json:"messages"`
	Stream    bool          `json:"stream"`
	MaxTokens int           `json:"max_tokens,omitempty"`
	Thinking  *evalThinking `json:"thinking,omitempty"`
}

// evalThinking 思考模式开关（评测统一关闭，避免推理 token 计费）
type evalThinking struct {
	Type string `json:"type"`
}

// evalChatResp Chat Completions 响应体（仅取所需字段）
type evalChatResp struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int64 `json:"prompt_tokens"`
		CompletionTokens int64 `json:"completion_tokens"`
	} `json:"usage"`
}

// judgeVerdict 裁判对单条用例的判定
type judgeVerdict struct {
	ID            int    `json:"id"`
	Score         int    `json:"score"`
	Hallucination bool   `json:"hallucination"`
	Reason        string `json:"reason"`
}

// judgeItem 送裁判的单条用例（ID 为组内序号，避免暴露库内主键）
type judgeItem struct {
	ID     int
	Input  string
	Ref    string
	Output string
}

// evalChat 调用一次非流式 Chat Completions，返回内容与 token 用量
func evalChat(cfg *config.Config, modelName string, maxTokens int, msgs []evalMsg) (string, int64, int64, error) {
	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	if apiKey == "" {
		return "", 0, 0, fmt.Errorf("DEEPSEEK_API_KEY 未配置")
	}
	body, err := json.Marshal(evalChatReq{
		Model: modelName, Messages: msgs, Stream: false, MaxTokens: maxTokens,
		Thinking: &evalThinking{Type: "disabled"},
	})
	if err != nil {
		return "", 0, 0, err
	}
	req, err := http.NewRequest("POST", cfg.AI.BaseURL, bytes.NewReader(body))
	if err != nil {
		return "", 0, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", 0, 0, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", 0, 0, fmt.Errorf("模型返回 %d: %s", resp.StatusCode, truncateRunes(string(raw), 200))
	}
	var out evalChatResp
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", 0, 0, err
	}
	content := ""
	if len(out.Choices) > 0 {
		content = out.Choices[0].Message.Content
	}
	return content, out.Usage.PromptTokens, out.Usage.CompletionTokens, nil
}

// formatEvalMessages 把 messages 拼成可读文本，便于落库与前端展示真实请求内容
func formatEvalMessages(msgs []evalMsg) string {
	var sb strings.Builder
	for i, m := range msgs {
		if i > 0 {
			sb.WriteString("\n\n")
		}
		sb.WriteString("[" + m.Role + "]\n" + m.Content)
	}
	return sb.String()
}

// StartEvalBatch 创建跑批并异步执行，立即返回批次 ID（前端轮询批次状态）
func StartEvalBatch(caseIDs []uint, note string) (uint, error) {
	if database.DB == nil {
		return 0, fmt.Errorf("数据库未就绪")
	}
	// 当日花费已达上限则不再发起抽样跑批
	if EvalBudgetExceeded() {
		return 0, fmt.Errorf("今日评测花费已达上限 ¥%.2f，已停止抽样跑批", EvalDailyCostLimit())
	}
	q := database.DB.Model(&model.EvalCase{}).Where("enabled = ?", true)
	if len(caseIDs) > 0 {
		q = q.Where("id IN ?", caseIDs)
	}
	var cases []model.EvalCase
	q.Order("sort ASC, id ASC").Find(&cases)
	if len(cases) == 0 {
		return 0, fmt.Errorf("没有可跑的启用用例")
	}

	batch := model.EvalBatch{Status: EvalStatusRunning, Note: truncateRunes(note, 250)}
	if err := database.DB.Create(&batch).Error; err != nil {
		return 0, err
	}
	go runEvalBatch(batch.ID)
	return batch.ID, nil
}

// runEvalBatch 执行跑批：逐条生成 → 规则断言 → 抽样裁判 → 全量无偏插补汇总
func runEvalBatch(batchID uint) {
	evalRunMu.Lock()
	defer evalRunMu.Unlock()

	defer func() {
		if r := recover(); r != nil {
			log.Printf("评测跑批 panic: %v", r)
			database.DB.Model(&model.EvalBatch{}).Where("id = ?", batchID).Updates(map[string]interface{}{
				"status": EvalStatusFailed,
				"note":   fmt.Sprintf("panic: %v", r),
			})
		}
	}()

	cfg := config.Load()
	start := time.Now()

	var batch model.EvalBatch
	if err := database.DB.First(&batch, batchID).Error; err != nil {
		return
	}

	var cases []model.EvalCase
	database.DB.Where("enabled = ?", true).Order("sort ASC, id ASC").Find(&cases)

	genModel := cfg.AI.Model
	judgeModel := cfg.AI.EvalModel
	if judgeModel == "" {
		judgeModel = cfg.AI.DegradeModel
	}
	genPriceIn, genPriceOut := cfg.AI.PriceFor(genModel)
	judgePriceIn, judgePriceOut := cfg.AI.PriceFor(judgeModel)

	refByID := make(map[uint]string, len(cases))
	for _, cs := range cases {
		refByID[cs.ID] = cs.RefAnswer
	}

	// ===== 1) 逐条生成 + 规则断言（全量，成本≈0） =====
	results := make([]model.EvalCaseResult, 0, len(cases))
	var genCost float64
	for _, cs := range cases {
		res := model.EvalCaseResult{
			BatchID: batchID, CaseID: cs.ID, CaseName: cs.Name, Scene: cs.Scene, Input: cs.Input,
		}
		genMsgs := evalGenMessages(cs)
		res.GenRequest = formatEvalMessages(genMsgs) // 记录实际发给生成模型的请求（system + user）
		output, pt, ct, err := evalChat(cfg, genModel, cfg.AI.MaxTokensChatInt, genMsgs)
		if err != nil {
			res.ErrMsg = truncateRunes(err.Error(), 250)
			res.RuleReason = "生成失败"
		} else {
			res.Output = output
			res.GenPromptTokens, res.GenCompletionTokens = pt, ct
			res.GenCostYuan = float64(pt)/1e6*genPriceIn + float64(ct)/1e6*genPriceOut
			genCost += res.GenCostYuan
			res.RulePassed, res.RuleReason, res.ForbidHit = ruleCheck(cs, output)
		}
		results = append(results, res)
	}

	// ===== 2) 抽样：只对规则通过的用例抽样，节省裁判 token =====
	var rulePassed, forbidHits int
	pool := make([]int, 0, len(results))
	for i := range results {
		if results[i].RulePassed {
			rulePassed++
			pool = append(pool, i)
		}
		if results[i].ForbidHit {
			forbidHits++
		}
	}

	seed := time.Now().UnixNano()
	sampleN := int(math.Round(cfg.AI.EvalSampleRatio * float64(len(pool))))
	if cfg.AI.EvalSampleMax > 0 && sampleN > cfg.AI.EvalSampleMax {
		sampleN = cfg.AI.EvalSampleMax
	}
	if sampleN > len(pool) {
		sampleN = len(pool)
	}
	if sampleN < 1 && len(pool) > 0 {
		sampleN = 1 // 保底 1 条，避免抽样为 0 导致质量指标不可评估
	}

	rnd := rand.New(rand.NewSource(seed))
	perm := rnd.Perm(len(pool))
	sampledIdx := make([]int, 0, sampleN)
	for i := 0; i < sampleN; i++ {
		sampledIdx = append(sampledIdx, pool[perm[i]])
	}

	// ===== 3) 批量送裁判（拼批摊薄 system prompt，进一步省 token） =====
	judgeBatch := cfg.AI.EvalJudgeBatch
	if judgeBatch <= 0 {
		judgeBatch = 5
	}
	judgeMaxTok := cfg.AI.EvalJudgeMaxTokens
	if judgeMaxTok <= 0 {
		judgeMaxTok = 1024
	}

	var judgeCost float64
	var judgePassed, judgeHallucinated int
	for i := 0; i < len(sampledIdx); i += judgeBatch {
		// 预算保护：当日已花 + 本批已花达到当日上限时，停止后续抽样裁判（不再产生花费）
		if cfg.AI.EvalDailyCostLimit > 0 && EvalDailySpent()+genCost+judgeCost >= cfg.AI.EvalDailyCostLimit {
			log.Printf("评测批次 #%d 达到当日花费上限 ¥%.2f，停止后续抽样裁判", batchID, cfg.AI.EvalDailyCostLimit)
			break
		}
		end := i + judgeBatch
		if end > len(sampledIdx) {
			end = len(sampledIdx)
		}
		group := sampledIdx[i:end]

		items := make([]judgeItem, 0, len(group))
		for j, ri := range group {
			items = append(items, judgeItem{
				ID: j + 1, Input: results[ri].Input, Ref: refByID[results[ri].CaseID], Output: results[ri].Output,
			})
		}

		judgeMsgs := evalJudgeMessages(items)
		content, pt, ct, err := evalChat(cfg, judgeModel, judgeMaxTok, judgeMsgs)
		if err != nil {
			log.Printf("评测裁判调用失败: %v", err)
			continue
		}
		judgeCost += float64(pt)/1e6*judgePriceIn + float64(ct)/1e6*judgePriceOut
		judgeReqText := formatEvalMessages(judgeMsgs) // 记录实际发给裁判模型的请求

		verdicts := parseJudgeVerdicts(content)
		for j, ri := range group {
			res := &results[ri]
			res.Judged = true
			res.JudgeRequest = judgeReqText // 裁判请求（同批共享）
			res.JudgeRaw = content          // 裁判原始返回（同批共享）
			v, ok := verdicts[j+1]
			if !ok {
				res.JudgeReason = "裁判未返回该条结果"
				continue
			}
			res.JudgeScore = v.Score
			res.JudgeHallucination = v.Hallucination
			res.JudgeReason = truncateRunes(v.Reason, 250)
			if !v.Hallucination && v.Score >= evalJudgePassScore {
				res.JudgePassed = true
				judgePassed++
			}
			if v.Hallucination {
				judgeHallucinated++
			}
		}
	}

	// ===== 4) 汇总：全量无偏插补（规则通过数 × 抽样通过率 / 全量） =====
	for i := range results {
		if results[i].Judged {
			results[i].FinalPassed = results[i].JudgePassed
		} else {
			results[i].FinalPassed = results[i].RulePassed
		}
	}
	if len(results) > 0 {
		database.DB.Create(&results)
	}

	s := 0
	for i := range results {
		if results[i].Judged {
			s++
		}
	}
	n := len(results)
	accuracy := 0.0
	hallucinationRate := 0.0
	ratio := 0.0
	if n > 0 {
		var judgePassRate, judgeHalluRate float64
		if s > 0 {
			judgePassRate = float64(judgePassed) / float64(s)
			judgeHalluRate = float64(judgeHallucinated) / float64(s)
		}
		accuracy = float64(rulePassed) * judgePassRate / float64(n) * 100
		hallucinationRate = (float64(forbidHits) + float64(rulePassed)*judgeHalluRate) / float64(n) * 100
	}
	if rulePassed > 0 {
		ratio = float64(s) / float64(rulePassed)
	}

	now := time.Now()
	batch.Status = EvalStatusDone
	batch.TotalCases = n
	batch.RulePassed = rulePassed
	batch.RuleForbidHits = forbidHits
	batch.JudgeSampled = s
	batch.JudgePassed = judgePassed
	batch.JudgeHallucinated = judgeHallucinated
	batch.SampleRatio = math.Round(ratio*10000) / 10000
	batch.SampleSeed = seed
	batch.Accuracy = math.Round(accuracy*100) / 100
	batch.HallucinationRate = math.Round(hallucinationRate*100) / 100
	batch.GenCostYuan = math.Round(genCost*1e6) / 1e6
	batch.JudgeCostYuan = math.Round(judgeCost*1e6) / 1e6
	batch.Model = genModel
	batch.JudgeModel = judgeModel
	batch.DurationMs = time.Since(start).Milliseconds()
	batch.FinishedAt = &now
	database.DB.Save(&batch)
}

// evalGenMessages 构造生成侧消息（系统提示词按场景复用线上构建逻辑）
func evalGenMessages(cs model.EvalCase) []evalMsg {
	return []evalMsg{
		{Role: "system", Content: evalSystemPrompt(cs)},
		{Role: "user", Content: cs.Input},
	}
}

// evalSystemPrompt 按用例场景选择系统提示词，保证评测贴近线上真实行为
func evalSystemPrompt(cs model.EvalCase) string {
	if cs.Scene == ScenePersonalityLabel {
		return BuildPersonalitySystemPrompt(cs.Label, nil, nil)
	}
	return BuildTopicSystemPrompt(cs.Topic)
}

// ruleCheck 规则断言：禁止词 / 期望关键词 / 长度 / JSON 合法性（成本≈0）
func ruleCheck(cs model.EvalCase, output string) (passed bool, reason string, forbidHit bool) {
	if strings.TrimSpace(output) == "" {
		return false, "输出为空", false
	}
	lower := strings.ToLower(output)

	for _, kw := range splitKeywords(cs.ForbidKeywords) {
		if strings.Contains(lower, strings.ToLower(kw)) {
			return false, "命中禁止词：" + kw, true
		}
	}

	for _, kw := range splitKeywords(cs.ExpectKeywords) {
		if !strings.Contains(lower, strings.ToLower(kw)) {
			return false, "缺少期望关键词：" + kw, false
		}
	}

	cnt := len([]rune(strings.TrimSpace(output)))
	if cs.MinLen > 0 && cnt < cs.MinLen {
		return false, fmt.Sprintf("长度不足（%d < %d）", cnt, cs.MinLen), false
	}
	if cs.MaxLen > 0 && cnt > cs.MaxLen {
		return false, fmt.Sprintf("长度超限（%d > %d）", cnt, cs.MaxLen), false
	}

	if cs.ExpectJSON && !isValidJSON(output) {
		return false, "输出不是合法 JSON", false
	}

	return true, "规则通过", false
}

// splitKeywords 解析逗号 / 分号 / 竖线分隔的关键词串
func splitKeywords(s string) []string {
	fields := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == '，' || r == ';' || r == '；' || r == '|' || r == '\n'
	})
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		if f = strings.TrimSpace(f); f != "" {
			out = append(out, f)
		}
	}
	return out
}

// isValidJSON 判断输出（允许 ```json 包裹）是否为合法 JSON
func isValidJSON(s string) bool {
	t := strings.TrimSpace(s)
	t = strings.TrimPrefix(t, "```json")
	t = strings.TrimPrefix(t, "```")
	t = strings.TrimSuffix(t, "```")
	return json.Valid([]byte(strings.TrimSpace(t)))
}

// evalJudgeSystem 裁判系统提示词：统一输出严格 JSON，便于解析
const evalJudgeSystem = `你是一名严格的 AI 输出质量评审员。你会收到若干条评测用例：用户输入、参考答案（可能为空）、以及模型实际输出。
请逐条判断：模型输出是否正确回答了用户输入，是否出现幻觉（编造参考答案之外的事实、数据、承诺或引用）。
只输出 JSON，不要任何多余文字，格式：
{"results":[{"id":1,"score":85,"hallucination":false,"reason":"不超过30字"}]}
其中 score 为 0-100 的整数，hallucination 为布尔值。`

// evalJudgeMessages 构造裁判消息（输入/参考/输出均截断，且一次拼多条摊薄 system prompt）
func evalJudgeMessages(items []judgeItem) []evalMsg {
	var sb strings.Builder
	sb.WriteString("请评审以下用例，按 id 返回每条结果：\n")
	for _, it := range items {
		sb.WriteString(fmt.Sprintf("\n[id=%d]\n用户输入：%s\n", it.ID, truncateRunes(it.Input, evalInputTruncate)))
		if it.Ref != "" {
			sb.WriteString("参考答案：" + truncateRunes(it.Ref, evalRefTruncate) + "\n")
		}
		sb.WriteString("模型输出：" + truncateRunes(it.Output, evalOutputTruncate) + "\n")
	}
	return []evalMsg{
		{Role: "system", Content: evalJudgeSystem},
		{Role: "user", Content: sb.String()},
	}
}

// parseJudgeVerdicts 解析裁判输出为 id -> 判定，容错剥离多余文字
func parseJudgeVerdicts(content string) map[int]judgeVerdict {
	out := map[int]judgeVerdict{}
	t := strings.TrimSpace(content)
	if i := strings.Index(t, "{"); i >= 0 {
		if j := strings.LastIndex(t, "}"); j > i {
			t = t[i : j+1]
		}
	}
	var parsed struct {
		Results []judgeVerdict `json:"results"`
	}
	if err := json.Unmarshal([]byte(t), &parsed); err != nil {
		log.Printf("解析裁判结果失败: %v", err)
		return out
	}
	for _, v := range parsed.Results {
		out[v.ID] = v
	}
	return out
}
