package main

import (
	"context"
	"fmt"
	"strings"
)

// 默认评估标准，逐字来自论文 Section 3：
// alignment / plausibility / novelty / testability / safety。
const defaultCriteria = `alignment with research goal, plausibility, novelty, testability, safety`

// generation 对应 Generation agent：生成初始假设并做模拟科学辩论迭代。
// 论文 §3.3.1：simulates scientific debates via self-critique and self-play。
func generation(ctx context.Context, llm LLM, goal, feedback string, want int) ([]Hypothesis, error) {
	sys := "ROLE:GENERATION\n" +
		"Generate initial research hypotheses and proposals for the goal.\n" +
		"Criteria: " + defaultCriteria + ".\n" +
		"Use simulated scientific debates (self-critique, self-play) to refine.\n" +
		"Output one hypothesis per line, prefixed H1:, H2:, ..."
	user := "GOAL:" + goal + "\nSCIENTIST FEEDBACK:" + feedback +
		"\nGenerate " + fmt.Sprint(want) + " hypotheses."
	text, err := llm.Complete(ctx, sys, user)
	if err != nil {
		return nil, err
	}
	return buildHypotheses(text, "H", "generation", 0), nil
}

// reviewSpec 一条 review 的定义：kind 名 + 该 review 的 system 指令。
// 六种 kind 逐字来自论文 §3.3.2。
type reviewSpec struct {
	kind string
	sys  string
}

var reviewSpecs = []reviewSpec{
	{"initial review", "Quickly check correctness, quality, novelty, preliminary safety WITHOUT external tools. Discard flawed ones."},
	{"full review", "Use literature/web search. Scrutinize assumptions and reasoning; judge novelty against prior work."},
	{"deep verification review", "Decompose into constituent assumptions, then sub-assumptions; decontextualize and independently verify each."},
	{"observation review", "Check if the hypothesis explains long-tail observations from prior experiments better than existing accounts."},
	{"simulation review", "Simulate the mechanism or proposed experiment step by step; identify failure scenarios."},
	{"recurrent/tournament review", "Adapt review using growing knowledge and tournament results; identify recurring issues."},
}

// reflectAll 对应 Reflection agent：逐个执行六种 review。
func reflectAll(ctx context.Context, llm LLM, h Hypothesis, meta string) ([]Review, error) {
	out := make([]Review, 0, len(reviewSpecs))
	for _, spec := range reviewSpecs {
		sys := "ROLE:REFLECTION\n" + spec.kind + "\n" + spec.sys +
			"\nCriteria: " + defaultCriteria + ".\n" +
			"Reply VERDICT: positive|negative|neutral then CRITIQUE: ..."
		user := "META-REVIEW FEEDBACK:\n" + meta + "\n\nHYPOTHESIS:\n" + h.Text
		text, err := llm.Complete(ctx, sys, user)
		if err != nil {
			return nil, err
		}
		r := parseReview(text)
		r.Kind = spec.kind
		out = append(out, r)
	}
	return out, nil
}

// evolutionStrategies 逐字对应论文 §3.3.5 的七种改进方式。
var evolutionStrategies = []string{
	"enhancement through grounding",
	"coherence, practicality and feasibility improvements",
	"inspiration from existing hypotheses",
	"combination", "simplification", "out-of-box thinking",
}

// evolve 对应 Evolution agent：生成新假设，不修改/替换已有假设（论文 §3.3.5 明确）。
func evolve(ctx context.Context, llm LLM, goal string, top []Hypothesis, meta string, round int) ([]Hypothesis, error) {
	sys := "ROLE:EVOLUTION\n" +
		"Generate NEW hypotheses from top-ranked ones. Do not modify or replace existing hypotheses.\n" +
		"Strategies: " + strings.Join(evolutionStrategies, "; ") + ".\n" +
		"Output one new hypothesis per line, prefixed E1:, E2:, ..."
	user := "META-REVIEW FEEDBACK:\n" + meta + "\n\nGOAL:" + goal +
		"\n\nTOP HYPOTHESES:\n" + joinHypotheses(top)
	text, err := llm.Complete(ctx, sys, user)
	if err != nil {
		return nil, err
	}
	return buildHypotheses(text, "E", "evolution", round), nil
}

// metaReview 对应 Meta-review agent：综合所有 review，识别反复出现的问题。
// 论文：反馈 append 到所有 agent 的 prompt，不经反向传播/微调/RL。
func metaReview(ctx context.Context, llm LLM, reviews []Review) (string, error) {
	sys := "ROLE:METAREVIEW\n" +
		"Synthesize insights from all reviews into a meta-review critique.\n" +
		"Identify recurring patterns to improve other agents in the next iteration."
	user := "REVIEWS:\n" + joinReviews(reviews)
	return llm.Complete(ctx, sys, user)
}

// judge 对应 Ranking agent 的 pairwise comparison。
// multi=true 时用多轮科学辩论（论文 §3.3.3 top-ranked multi-turn debates）。
func judge(ctx context.Context, llm LLM, goal, a, b string, multi bool) (string, error) {
	sys := "ROLE:RANKING\n" +
		"Elo-based tournament via pairwise comparison.\n" +
		"Focus on novelty, correctness, testability. Reply with exactly A or B."
	if !multi {
		text, err := llm.Complete(ctx, sys, "GOAL:"+goal+"\n\nA:\n"+a+"\n\nB:\n"+b+"\n\nWhich is better?")
		if err != nil {
			return "", err
		}
		return verdict(text), nil
	}
	return multiDebate(ctx, llm, sys, goal, a, b)
}

// multiDebate 多轮科学辩论：双方陈述→反驳→裁决（工程决策：具体轮次结构论文未给）。
func multiDebate(ctx context.Context, llm LLM, sys, goal, a, b string) (string, error) {
	turns := []Turn{
		{Role: "user", Content: "GOAL:" + goal + "\nA:\n" + a + "\nB:\n" + b + "\nArgue which is better, favor A."},
	}
	first, err := llm.CompleteMulti(ctx, sys, turns)
	if err != nil {
		return "", err
	}
	turns = append(turns, Turn{Role: "assistant", Content: first})
	turns = append(turns, Turn{Role: "user", Content: "Now argue the opposing view, favor B."})
	second, err := llm.CompleteMulti(ctx, sys, turns)
	if err != nil {
		return "", err
	}
	turns = append(turns, Turn{Role: "assistant", Content: second})
	turns = append(turns, Turn{Role: "user", Content: "Based on both arguments, which is better? Reply exactly A or B."})
	final, err := llm.CompleteMulti(ctx, sys, turns)
	if err != nil {
		return "", err
	}
	return verdict(final), nil
}

func buildHypotheses(text, prefix, source string, round int) []Hypothesis {
	lines := numberedLines(text, prefix)
	out := make([]Hypothesis, 0, len(lines))
	for _, line := range lines {
		h := newHypothesis(line)
		h.Source = source
		h.BornRound = round
		out = append(out, h)
	}
	return out
}

func joinHypotheses(hs []Hypothesis) string {
	var b strings.Builder
	for i, h := range hs {
		fmt.Fprintf(&b, "%d. [elo %.0f] %s\n", i+1, h.Elo, h.Text)
	}
	return b.String()
}

func joinReviews(rs []Review) string {
	var b strings.Builder
	for i, r := range rs {
		fmt.Fprintf(&b, "%d. %s / %s: %s\n", i+1, r.Kind, r.Verdict, r.Critique)
	}
	return b.String()
}
