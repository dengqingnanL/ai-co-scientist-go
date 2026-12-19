package main

// Hypothesis 对应论文中的 research hypothesis / proposal。
type Hypothesis struct {
	ID        string   `json:"id"`
	Text      string   `json:"text"`
	Source    string   `json:"source"` // "generation" | "evolution"
	Elo       float64  `json:"elo"`
	Matches   int      `json:"matches"`
	Wins      int      `json:"wins"`
	BornRound int      `json:"born_round"`
	Reviews   []Review `json:"reviews"`
	Duplicate bool     `json:"duplicate"`
}

// Review 对应 Reflection agent 产出的一种评审。
type Review struct {
	Kind     string `json:"kind"`
	Verdict  string `json:"verdict"`
	Critique string `json:"critique"`
}

// MetaReview 对应 Meta-review agent 的跨轮反馈。
type MetaReview struct {
	Round    int    `json:"round"`
	Critique string `json:"critique"`
}

// Stats 对应 Supervisor 周期性计算并写入 context memory 的统计量。
type Stats struct {
	TotalGenerated int     `json:"total_generated"`
	TotalMatches   int     `json:"total_matches"`
	TotalReviews   int     `json:"total_reviews"`
	AvgElo         float64 `json:"avg_elo"`
	GenAvgElo      float64 `json:"gen_avg_elo"`
	EvolAvgElo     float64 `json:"evol_avg_elo"`
}

// ContextState 是持久 context memory 的内容，对应论文 persistent context memory。
type ContextState struct {
	Goal              string       `json:"goal"`
	ScientistFeedback string       `json:"scientist_feedback"`
	Round             int          `json:"round"`
	Hypotheses        []Hypothesis `json:"hypotheses"`
	MetaReviews       []MetaReview `json:"meta_reviews"`
	Stats             Stats        `json:"stats"`
	RoundTopElo       []float64    `json:"round_top_elo"`
}

// Config 是运行时配置，不写入持久层（APIKey 绝不落盘）。
type Config struct {
	Keywords      string
	Backend       string
	APIBase       string
	APIKey        string
	Model         string
	MaxRounds     int
	NumHypotheses int
	NumWorkers    int
	StateFile     string
	Feedback      string
}
