package main

import (
	"context"
	"fmt"
	"sync"
)

// Supervisor 对应论文 Supervisor agent：编排 worker、分配资源、写 context memory。
type Supervisor struct {
	llm     LLM
	cfg     Config
	mem     *MemoryStore
	state   *ContextState
	metaTxt string
}

func NewSupervisor(llm LLM, cfg Config, mem *MemoryStore, state *ContextState) *Supervisor {
	return &Supervisor{llm: llm, cfg: cfg, mem: mem, state: state}
}

// Run 驱动多轮自改进循环。论文：系统持续异步运行，周期写状态，判断是否终止。
func (s *Supervisor) Run(ctx context.Context) error {
	for round := 1; round <= s.cfg.MaxRounds; round++ {
		stepf("Run: ===== 第 %d/%d 轮开始 =====", round, s.cfg.MaxRounds)
		s.state.Round = round
		if err := s.round(ctx, round); err != nil {
			return err
		}
		s.writeStats()
		s.recordTopElo()
		if err := s.mem.Save(s.state); err != nil {
			return err
		}
		stepf("Run: 第 %d 轮结束，context memory 已落盘", round)
		fmt.Printf("[round %d] hypotheses=%d matches=%d reviews=%d avgElo=%.1f\n",
			round, len(s.state.Hypotheses), s.state.Stats.TotalMatches,
			s.state.Stats.TotalReviews, s.state.Stats.AvgElo)
	}
	return nil
}

func (s *Supervisor) round(ctx context.Context, round int) error {
	stepf("round: 调用 addGeneration()（仅第1轮生成初始假设）")
	if err := s.addGeneration(ctx, round); err != nil {
		return err
	}
	stepf("round: 调用 reviewAll()（六种 review，worker 池并发）")
	if err := s.reviewAll(ctx); err != nil {
		return err
	}
	stepf("round: 调用 playTournament()（proximity建图→去重→配对→Elo赛）")
	if err := s.playTournament(ctx); err != nil {
		return err
	}
	stepf("round: 调用 addEvolution()（第2轮起，从top假设生成新假设）")
	if err := s.addEvolution(ctx, round); err != nil {
		return err
	}
	stepf("round: 调用 refreshMeta()（meta-review 反馈供下一轮）")
	return s.refreshMeta(ctx)
}

func (s *Supervisor) addGeneration(ctx context.Context, round int) error {
	if round > 1 {
		return nil
	}
	hs, err := generation(ctx, s.llm, s.state.Goal, s.state.ScientistFeedback, s.cfg.NumHypotheses)
	if err != nil {
		return err
	}
	s.state.Hypotheses = append(s.state.Hypotheses, hs...)
	s.state.Stats.TotalGenerated += len(hs)
	return nil
}

func (s *Supervisor) addEvolution(ctx context.Context, round int) error {
	if round < 2 {
		return nil
	}
	hs, err := evolve(ctx, s.llm, s.state.Goal, s.topHypotheses(3), s.metaTxt, round)
	if err != nil {
		return err
	}
	s.state.Hypotheses = append(s.state.Hypotheses, hs...)
	s.state.Stats.TotalGenerated += len(hs)
	return nil
}

func (s *Supervisor) topHypotheses(n int) []Hypothesis {
	order := rankByElo(s.state.Hypotheses)
	if n > len(order) {
		n = len(order)
	}
	out := make([]Hypothesis, 0, n)
	for _, i := range order[:n] {
		out = append(out, s.state.Hypotheses[i])
	}
	return out
}

// reviewAll 用 worker 池并发评审（论文 §3.1 异步任务框架）。
// 每个假设执行全部六种 review（论文 §3.3.2）。
func (s *Supervisor) reviewAll(ctx context.Context) error {
	type job struct{ idx int }
	jobs := make(chan job)
	errs := make(chan error, len(s.state.Hypotheses))
	var wg sync.WaitGroup
	for w := 0; w < s.cfg.NumWorkers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				if len(s.state.Hypotheses[j.idx].Reviews) >= len(reviewSpecs) {
					continue
				}
				reviews, err := reflectAll(ctx, s.llm, s.state.Hypotheses[j.idx], s.metaTxt)
				if err != nil {
					errs <- err
					continue
				}
				s.state.Hypotheses[j.idx].Reviews = reviews
			}
		}()
	}
	for i := range s.state.Hypotheses {
		jobs <- job{idx: i}
	}
	close(jobs)
	wg.Wait()
	close(errs)
	for err := range errs {
		return err
	}
	s.state.Stats.TotalReviews = len(s.state.Hypotheses) * len(reviewSpecs)
	return nil
}

func (s *Supervisor) playTournament(ctx context.Context) error {
	order := rankByElo(s.state.Hypotheses)
	g := buildProximityGraph(s.state.Hypotheses, defaultProximityThreshold)
	markDuplicates(s.state.Hypotheses, g, defaultDupThreshold)
	stepf("playTournament: buildProximityGraph 建图，edges=%d；markDuplicates 去重", len(g.Edges))
	pairs := pickMatches(s.state.Hypotheses, order, len(order)/2, g)
	stepf("playTournament: pickMatches 选出 %d 场对阵，交给 playTournaments 并发执行", len(pairs))
	if err := playTournaments(ctx, s.llm, s.state.Goal, s.state.Hypotheses, pairs, s.cfg.NumWorkers); err != nil {
		return err
	}
	s.state.Stats.TotalMatches += len(pairs)
	return nil
}

func (s *Supervisor) refreshMeta(ctx context.Context) error {
	var all []Review
	for _, h := range s.state.Hypotheses {
		all = append(all, h.Reviews...)
	}
	if len(all) == 0 {
		return nil
	}
	text, err := metaReview(ctx, s.llm, all)
	if err != nil {
		return err
	}
	s.metaTxt = text
	s.state.MetaReviews = append(s.state.MetaReviews,
		MetaReview{Round: s.state.Round, Critique: text})
	return nil
}

// writeStats 论文 §3.2：统计含假设数、锦标赛进度；§3.3 含 Generation vs Evolution 效果分析。
func (s *Supervisor) writeStats() {
	var sum, genSum, evolSum float64
	var genN, evolN int
	for _, h := range s.state.Hypotheses {
		sum += h.Elo
		switch h.Source {
		case "generation":
			genSum += h.Elo
			genN++
		case "evolution":
			evolSum += h.Elo
			evolN++
		}
	}
	n := len(s.state.Hypotheses)
	if n > 0 {
		s.state.Stats.AvgElo = sum / float64(n)
	}
	if genN > 0 {
		s.state.Stats.GenAvgElo = genSum / float64(genN)
	}
	if evolN > 0 {
		s.state.Stats.EvolAvgElo = evolSum / float64(evolN)
	}
}

func (s *Supervisor) recordTopElo() {
	order := rankByElo(s.state.Hypotheses)
	if len(order) == 0 {
		return
	}
	s.state.RoundTopElo = append(s.state.RoundTopElo, s.state.Hypotheses[order[0]].Elo)
}
