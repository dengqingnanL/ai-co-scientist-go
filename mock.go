package main

import (
	"fmt"
	"strings"
)

// mockReply 根据 system 里的角色标签返回确定性文本，仅供离线演示。
// 真实研究价值必须接真实 LLM；mock 输出不代表任何真实科学结论。
func mockReply(system, user string) string {
	switch {
	case strings.Contains(system, "ROLE:GENERATION"):
		return mockGenerate(user)
	case strings.Contains(system, "ROLE:REFLECTION"):
		return mockReflect(user)
	case strings.Contains(system, "ROLE:RANKING"):
		return mockRank(user)
	case strings.Contains(system, "ROLE:EVOLUTION"):
		return mockEvolve(user)
	case strings.Contains(system, "ROLE:METAREVIEW"):
		return "Meta-review: 反复出现的问题是假设缺少可验证的量化指标；下一轮应优先补充可测量的预测与对照实验。"
	case strings.Contains(system, "ROLE:PROXIMITY"):
		return "1"
	default:
		return ""
	}
}

var seedHypotheses = []string{
	"研究 %s 的因果机制是否可被一个可测量的中介变量解释？",
	"在 %s 中引入对照干预后，核心指标的效应量是否显著高于基线？",
	"%s 的现有解释是否存在未被检验的边界条件？",
	"能否用低成本代理指标预测 %s 的高成本实验结果？",
	"%s 的失败案例是否共享一个可从数据识别的共同模式？",
}

func mockGenerate(user string) string {
	goal := extractGoal(user)
	var b strings.Builder
	for i, tpl := range seedHypotheses {
		b.WriteString(fmt.Sprintf("H%d: %s\n", i+1, fmt.Sprintf(tpl, goal)))
	}
	return b.String()
}

func mockReflect(user string) string {
	return "初评：假设与关键词相关，无明显自相矛盾；新颖性中等；\n" +
		"待验证：缺少可操作实验设计和量化指标；建议补充对照组。"
}

func mockRank(user string) string {
	// 从 user 里解析 A/B 两个假设的 Elo 数字，分高者胜（确定性）。
	a, b := parseTwoScores(user)
	if a >= b {
		return "A"
	}
	return "B"
}

func mockEvolve(user string) string {
	goal := extractGoal(user)
	strategy := []string{
		"补充可量化预测与对照设计",
		"引入文献支撑以填补推理缺口",
		"融合高排名假设的最佳要素",
	}
	var b strings.Builder
	for i, s := range strategy {
		b.WriteString(fmt.Sprintf("E%d: 聚焦 %s，%s后的改进假设。\n", i+1, goal, s))
	}
	return b.String()
}

func extractGoal(user string) string {
	if i := strings.Index(user, "GOAL:"); i >= 0 {
		s := user[i+5:]
		if j := strings.IndexByte(s, '\n'); j >= 0 {
			s = s[:j]
		}
		return strings.TrimSpace(s)
	}
	return "该主题"
}

// parseTwoScores 只取前两个独立数字，供 mock 确定性比较。
func parseTwoScores(user string) (float64, float64) {
	var nums []float64
	cur := ""
	flush := func() {
		if cur != "" {
			var v float64
			if _, err := fmt.Sscanf(cur, "%f", &v); err == nil {
				nums = append(nums, v)
			}
			cur = ""
		}
	}
	for _, r := range user {
		if (r >= '0' && r <= '9') || r == '.' {
			cur += string(r)
		} else {
			flush()
		}
	}
	flush()
	if len(nums) < 2 {
		return 1200, 1200
	}
	return nums[0], nums[1]
}
