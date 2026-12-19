package main

import (
	"context"
	"math"
	"sort"
	"sync"
)

// 论文事实：初始 Elo = 1200（论文 §3.3.3，只给初值，未给公式/K 值）。
const initialElo = 1200.0

// kFactor 工程决策：论文未给 K 值或更新公式，取常见值 32。
const kFactor = 32.0

// expected 标准 Elo 期望胜率。工程决策：论文未给公式。
func expected(ra, rb float64) float64 {
	return 1 / (1 + math.Pow(10, (rb-ra)/400))
}

// applyElo 标准 Elo 更新。工程决策：论文未给公式。
// scoreA=1 表示 A 胜，0 表示 A 负（0.5 表示平局）。
func applyElo(ra, rb, scoreA float64) (float64, float64) {
	ea := expected(ra, rb)
	eb := 1 - ea
	return ra + kFactor*(scoreA-ea), rb + kFactor*((1-scoreA)-eb)
}

// matchPair 跑一场 pairwise comparison 并更新 Elo/Matches/Wins。
// 论文 §3.3.3：ranking 通过 pairwise comparison 组织 Elo tournament。
// multi 透传 judge：top-ranked 多轮辩论，低排名单轮（见 playTournaments）。
func matchPair(ctx context.Context, llm LLM, goal string, a, b *Hypothesis, multi bool) error {
	winner, err := judge(ctx, llm, goal, a.Text, b.Text, multi)
	if err != nil {
		return err
	}
	scoreA := 1.0
	if winner == "B" {
		scoreA = 0
	}
	a.Elo, b.Elo = applyElo(a.Elo, b.Elo, scoreA)
	a.Matches++
	b.Matches++
	if scoreA == 1 {
		a.Wins++
	} else {
		b.Wins++
	}
	return nil
}

// rankByElo 返回按 Elo 降序的索引；Elo 相同则索引小的在前（稳定可复现，工程决策）。
func rankByElo(hs []Hypothesis) []int {
	idx := make([]int, len(hs))
	for i := range hs {
		idx[i] = i
	}
	sort.Slice(idx, func(i, j int) bool {
		if hs[idx[i]].Elo == hs[idx[j]].Elo {
			return idx[i] < idx[j]
		}
		return hs[idx[i]].Elo > hs[idx[j]].Elo
	})
	return idx
}

// pickMatches 依论文 §3.3.3 匹配优先级选对阵：
// (1) 更可能与相似假设比较（基于 Proximity 图 g.neighbors）；(2) 高排名/新假设优先。
// 跳过 Duplicate（论文 §3.3.4 de-duplication）。
// 工程决策：贪心配对，每个假设至多出现一次，保证并发写不同元素无竞态。
func pickMatches(hs []Hypothesis, order []int, perRound int, g ProximityGraph) [][2]int {
	var pairs [][2]int
	used := make([]bool, len(hs))
	for i := 0; i < len(order) && len(pairs) < perRound; i++ {
		a := order[i]
		if used[a] || hs[a].Duplicate {
			continue
		}
		b := pickOpponent(hs, order, i, a, used, g)
		if b < 0 {
			continue
		}
		pairs = append(pairs, [2]int{a, b})
		used[a], used[b] = true, true
	}
	return pairs
}

// pickOpponent 为 a 选对手：先在 proximity 邻居里找，再按 order 兜底。
// 工程决策：贪心取第一个可用者。
func pickOpponent(hs []Hypothesis, order []int, pos, a int, used []bool, g ProximityGraph) int {
	for _, b := range g.neighbors(a) {
		if b >= 0 && b < len(hs) && !used[b] && !hs[b].Duplicate {
			return b
		}
	}
	for j := pos + 1; j < len(order); j++ {
		b := order[j]
		if !used[b] && !hs[b].Duplicate {
			return b
		}
	}
	return -1
}

// playTournaments 并发跑 pickMatches 选出的对阵（worker 池 + channel 收集任务/错误）。
// 论文 §3.3.3：top-ranked 多轮辩论（multi=true），低排名单轮（multi=false）。
// 工程决策：按 Elo 排名，任一方属 top 50% 则该场 multi=true；workers<1 时按 1 处理。
// pickMatches 保证每个假设至多出现在一对里，故并发写 hs 不同元素安全。
func playTournaments(ctx context.Context, llm LLM, goal string, hs []Hypothesis, pairs [][2]int, workers int) error {
	if workers < 1 {
		workers = 1
	}
	order := rankByElo(hs)
	rankPos := make([]int, len(hs))
	for pos, idx := range order {
		rankPos[idx] = pos
	}
	topCount := len(hs) / 2 // 工程决策：top 50%

	type job struct {
		pair  [2]int
		multi bool
	}
	jobs := make(chan job)
	errs := make(chan error, len(pairs)) // buffered：worker 报错不阻塞

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				a, b := &hs[j.pair[0]], &hs[j.pair[1]]
				if err := matchPair(ctx, llm, goal, a, b, j.multi); err != nil {
					errs <- err
				}
			}
		}()
	}
	for _, p := range pairs {
		multi := rankPos[p[0]] < topCount || rankPos[p[1]] < topCount
		jobs <- job{pair: p, multi: multi}
	}
	close(jobs)
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}
