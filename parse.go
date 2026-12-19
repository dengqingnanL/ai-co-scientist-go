package main

import (
	"strconv"
	"strings"
)

// numberedLines 取形如 "H1: xxx" / "E2: xxx" 的行，返回内容部分。
func numberedLines(text, prefix string) []string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if len(line) < 2 || !strings.HasPrefix(line, prefix) {
			continue
		}
		rest := line[len(prefix):]
		if len(rest) == 0 || rest[0] < '0' || rest[0] > '9' {
			continue
		}
		if i := strings.IndexByte(rest, ':'); i >= 0 {
			content := strings.TrimSpace(rest[i+1:])
			if content != "" {
				out = append(out, content)
			}
		}
	}
	return out
}

func newHypothesis(text string) Hypothesis {
	return Hypothesis{Text: text, Elo: 1200, BornRound: 0}
}

// verdict 从 judge 输出里解析 A/B；默认 A（工程决策：论文只说"判断哪个更好"）。
func verdict(text string) string {
	t := strings.ToUpper(strings.TrimSpace(text))
	if strings.HasPrefix(t, "B") {
		return "B"
	}
	return "A"
}

func parseReview(text string) Review {
	r := Review{Kind: "initial review"}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "VERDICT:") {
			r.Verdict = strings.TrimSpace(strings.TrimPrefix(line, "VERDICT:"))
		}
		if strings.HasPrefix(line, "CRITIQUE:") {
			r.Critique += strings.TrimSpace(strings.TrimPrefix(line, "CRITIQUE:"))
		}
	}
	if r.Verdict == "" {
		r.Verdict = "neutral"
	}
	return r
}

// proximity 工程决策：论文只说"计算相似度建图"，未指定算法。
// 这里用 token Jaccard，确定性、无网络。
func proximity(a, b string) float64 {
	ta, tb := tokens(a), tokens(b)
	if len(ta) == 0 && len(tb) == 0 {
		return 1
	}
	inter := 0
	for w := range ta {
		if _, ok := tb[w]; ok {
			inter++
		}
	}
	union := len(ta) + len(tb) - inter
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}

func tokens(s string) map[string]bool {
	m := map[string]bool{}
	f := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return r == ' ' || r == '，' || r == '。' || r == '、' || r == ',' || r == '?' || r == '？'
	})
	for _, w := range f {
		m[w] = true
	}
	return m
}

func formatElo(f float64) string { return strconv.FormatFloat(f, 'f', 1, 64) }
