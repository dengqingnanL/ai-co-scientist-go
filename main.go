package main

import (
	"context"
	"flag"
	"fmt"
	"os"
)

func main() {
	stepf("main: parseFlags() 解析命令行参数")
	cfg := parseFlags()
	stepf("main: loadState() 读取/初始化 context memory")
	state := loadState(cfg)
	stepf("main: buildLLM() 选择后端 backend=%s", cfg.Backend)
	llm := buildLLM(cfg)
	sv := NewSupervisor(llm, cfg, NewMemoryStore(statePath(cfg)), state)

	stepf("main: Supervisor.Run() 开始多轮循环")
	if err := sv.Run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "run error:", err)
		os.Exit(1)
	}
	stepf("main: Run() 结束，printResult() 排序输出")
	printResult(state)
	printEvaluation(evaluate(state, cfg.Backend))
	dumpTraceSummary()
}

func parseFlags() Config {
	keywords := flag.String("keywords", "", "研究关键词（必填）")
	backend := flag.String("backend", "mock", "mock 或 openai")
	apiBase := flag.String("api-base", "https://api.openai.com/v1", "OpenAI 兼容 base URL")
	model := flag.String("model", "gpt-4o-mini", "模型名")
	rounds := flag.Int("rounds", 3, "迭代轮数")
	numH := flag.Int("hypotheses", 6, "初始假设数")
	workers := flag.Int("workers", 4, "并发评审 worker 数")
	stateFile := flag.String("state", "state.json", "context memory 路径")
	feedback := flag.String("feedback", "", "科学家反馈（自然语言，注入 generation）")
	flag.Parse()
	key := os.Getenv("OPENAI_API_KEY")
	if *backend == "openai" && key == "" {
		fmt.Fprintln(os.Stderr, "openai backend 需要 OPENAI_API_KEY")
		os.Exit(2)
	}
	return Config{
		Keywords: *keywords, Backend: *backend, APIBase: *apiBase,
		APIKey: key, Model: *model, MaxRounds: *rounds,
		NumHypotheses: *numH, NumWorkers: *workers, StateFile: *stateFile,
		Feedback: *feedback,
	}
}

func statePath(cfg Config) string {
	if p := os.Getenv("COSCIENTIST_STATE"); p != "" {
		return p
	}
	if p := cfg.StateFile; p != "" {
		return p
	}
	if cfg.Keywords != "" {
		return "state-" + cfg.Keywords + ".json"
	}
	return "state.json"
}

func loadState(cfg Config) *ContextState {
	mem := NewMemoryStore(statePath(cfg))
	state, err := mem.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "load state:", err)
		os.Exit(1)
	}
	if state.Goal == "" && cfg.Keywords != "" {
		state.Goal = cfg.Keywords
	}
	if cfg.Feedback != "" {
		state.ScientistFeedback = cfg.Feedback
	}
	if state.Goal == "" {
		fmt.Fprintln(os.Stderr, "必须用 -keywords 提供研究关键词")
		os.Exit(2)
	}
	return state
}

func buildLLM(cfg Config) LLM {
	if cfg.Backend == "openai" {
		return NewOpenAIClient(cfg.APIBase, cfg.APIKey, cfg.Model)
	}
	return &MockLLM{}
}

func printResult(s *ContextState) {
	order := rankByElo(s.Hypotheses)
	fmt.Println("\n=== 高价值研究问题（按 Elo 排序）===")
	for rank, i := range order {
		h := s.Hypotheses[i]
		fmt.Printf("%d. [Elo %s] %s\n", rank+1, formatElo(h.Elo), h.Text)
	}
	fmt.Printf("\n共 %d 个假设 / %d 场对比 / %d 轮\n",
		len(s.Hypotheses), s.Stats.TotalMatches, s.Round)
}
