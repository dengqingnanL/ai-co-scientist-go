package main

import (
	"fmt"
	"strings"
)

// Evaluation 是系统自改进证据。对应论文 §4：
// "Elo auto-evaluation rating is a key metric that guides the self-improvement feedback loops"。
//
// 证据等级声明（必须随结果一起呈现，不得省略）：
//   - 架构等价性：逐条对照论文 §3 原文实现，可核对。
//   - 算法正确性：单元测试覆盖 Elo/Jaccard/去重/持久化。
//   - 自改进趋势：RoundTopElo 随轮次变化；但 mock 后端为占位生成，趋势仅验证机制，不具科学意义。
//   - 科学有效性：论文 §4 用专家评审 + in vitro 实验验证；本系统接真实 LLM 后仍需外部实验验证，
//     系统本身只能产出"待验证假设"，不能自行证明其科学正确。
type Evaluation struct {
	Backend         string
	Rounds          int
	Hypotheses      int
	Duplicates      int
	Matches         int
	Reviews         int
	GenAvgElo       float64
	EvolAvgElo      float64
	TopEloFirst     float64
	TopEloLast      float64
	TopEloImproving bool
	EvidenceLevel   string
}

func evaluate(s *ContextState, backend string) Evaluation {
	e := Evaluation{
		Backend: backend, Rounds: s.Round,
		Hypotheses: len(s.Hypotheses), Matches: s.Stats.TotalMatches,
		Reviews:   s.Stats.TotalReviews,
		GenAvgElo: s.Stats.GenAvgElo, EvolAvgElo: s.Stats.EvolAvgElo,
	}
	for _, h := range s.Hypotheses {
		if h.Duplicate {
			e.Duplicates++
		}
	}
	if len(s.RoundTopElo) > 0 {
		e.TopEloFirst = s.RoundTopElo[0]
		e.TopEloLast = s.RoundTopElo[len(s.RoundTopElo)-1]
		e.TopEloImproving = e.TopEloLast > e.TopEloFirst
	}
	if backend == "mock" {
		e.EvidenceLevel = "机制验证（mock 占位生成，不构成科学证据）"
	} else {
		e.EvidenceLevel = "假设生成（需外部实验验证，系统不自行证明科学正确）"
	}
	return e
}

func printEvaluation(e Evaluation) {
	fmt.Println("\n=== 自改进评估（论文 §4 风格）===")
	fmt.Printf("后端=%s | 轮次=%d | 假设=%d(去重标记 %d) | 对比=%d | 评审=%d\n",
		e.Backend, e.Rounds, e.Hypotheses, e.Duplicates, e.Matches, e.Reviews)
	fmt.Printf("Generation 平均 Elo=%.1f | Evolution 平均 Elo=%.1f\n",
		e.GenAvgElo, e.EvolAvgElo)
	fmt.Printf("Top Elo: 首轮 %.1f → 末轮 %.1f | 上升=%t\n",
		e.TopEloFirst, e.TopEloLast, e.TopEloImproving)
	fmt.Println("证据等级：" + e.EvidenceLevel)
	fmt.Println("说明：" + strings.Join([]string{
		"架构等价性——对照 arXiv:2502.18864 §3 逐条实现；",
		"算法正确性——单元测试覆盖 Elo 零和/Jaccard 对称/去重/持久化；",
		"科学有效性——论文 §4 用专家+in vitro 验证，本系统只产出待验证假设。",
	}, ""))
}
