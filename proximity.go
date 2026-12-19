package main

// ProximityGraph 对应论文 §3.3.4 的 proximity graph：
// "calculates the similarity between research hypotheses and proposals, and builds a proximity graph"。
// Edges 与 Sim 一一对应；Adj 为邻接表，便于快速取邻居。
type ProximityGraph struct {
	Edges [][2]int  // 假设索引对
	Sim   []float64 // 与 Edges 对应的相似度
	Adj   [][]int   // 邻接表
}

// defaultProximityThreshold 工程决策：论文只说"计算相似度建图"，未指定阈值。
// 默认 0.3，调用方传此常量即为工程默认。
const defaultProximityThreshold = 0.3

// defaultDupThreshold 工程决策：论文说 proximity 用于 de-duplication，未给阈值。
// 默认 0.85。
const defaultDupThreshold = 0.85

// buildProximityGraph 两两计算相似度（复用 parse.go 的 proximity），超过 threshold 建边。
// 论文 §3.3.4：建图辅助 Ranking 组织比赛、聚类相似想法、去重；论文 §3.1：异步计算。
// 相似度算法见 proximity（工程决策：论文未指定具体算法）。
func buildProximityGraph(hs []Hypothesis, threshold float64) ProximityGraph {
	g := ProximityGraph{Adj: make([][]int, len(hs))}
	for i := 0; i < len(hs); i++ {
		for j := i + 1; j < len(hs); j++ {
			sim := proximity(hs[i].Text, hs[j].Text)
			if sim > threshold {
				g.Edges = append(g.Edges, [2]int{i, j})
				g.Sim = append(g.Sim, sim)
				g.Adj[i] = append(g.Adj[i], j)
				g.Adj[j] = append(g.Adj[j], i)
			}
		}
	}
	return g
}

// neighbors 返回与 i 相连的邻居索引（论文 §3.3.4 proximity graph 邻接查询）。
func (g ProximityGraph) neighbors(i int) []int {
	if i < 0 || i >= len(g.Adj) {
		return nil
	}
	return g.Adj[i]
}

// markDuplicates 论文明确：proximity 用于 de-duplication（§3.3.4）。
// 相似度 > dupThreshold 时，把"较新"的那个（BornRound 大，或相等时索引大）标记 Duplicate。
// dupThreshold 工程决策：论文未给阈值，默认 0.85。
func markDuplicates(hs []Hypothesis, g ProximityGraph, dupThreshold float64) {
	for e, edge := range g.Edges {
		if e >= len(g.Sim) || g.Sim[e] <= dupThreshold {
			continue
		}
		i, j := edge[0], edge[1]
		newer := i
		if hs[j].BornRound > hs[i].BornRound ||
			(hs[j].BornRound == hs[i].BornRound && j > i) {
			newer = j
		}
		hs[newer].Duplicate = true
	}
}
