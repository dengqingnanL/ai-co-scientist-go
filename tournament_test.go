package main

import (
	"math"
	"reflect"
	"testing"
)

func TestApplyElo(t *testing.T) {
	const base = 1200.0
	tests := []struct {
		name    string
		ra, rb  float64
		scoreA  float64
		aGoesUp bool
	}{
		{name: "A wins", ra: base, rb: base, scoreA: 1, aGoesUp: true},
		{name: "A loses", ra: base, rb: base, scoreA: 0, aGoesUp: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			na, nb := applyElo(tc.ra, tc.rb, tc.scoreA)
			deltaA := na - tc.ra
			deltaB := nb - tc.rb

			if tc.aGoesUp {
				if !(deltaA > 0) {
					t.Errorf("A should gain Elo, got delta %v", deltaA)
				}
				if !(deltaB < 0) {
					t.Errorf("B should lose Elo, got delta %v", deltaB)
				}
			} else {
				if !(deltaA < 0) {
					t.Errorf("A should lose Elo, got delta %v", deltaA)
				}
				if !(deltaB > 0) {
					t.Errorf("B should gain Elo, got delta %v", deltaB)
				}
			}

			// 零和：A 的升幅应约等于 B 的降幅。
			if math.Abs(deltaA+deltaB) > 1e-9 {
				t.Errorf("Elo changes not symmetric: A delta %v, B delta %v, sum %v", deltaA, deltaB, deltaA+deltaB)
			}
		})
	}
}

func TestExpected(t *testing.T) {
	tests := []struct {
		name   string
		ra, rb float64
		check  func(float64) bool
	}{
		{name: "equal ratings", ra: 1200, rb: 1200, check: func(g float64) bool { return math.Abs(g-0.5) < 1e-9 }},
		{name: "higher rating", ra: 1300, rb: 1200, check: func(g float64) bool { return g > 0.5 }},
		{name: "lower rating", ra: 1100, rb: 1200, check: func(g float64) bool { return g < 0.5 }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := expected(tc.ra, tc.rb)
			if !tc.check(got) {
				t.Errorf("expected(%v, %v) = %v, check failed", tc.ra, tc.rb, got)
			}
		})
	}
}

func TestRankByElo(t *testing.T) {
	hs := []Hypothesis{
		{ID: "low", Elo: 1000},
		{ID: "high", Elo: 1400},
		{ID: "mid", Elo: 1200},
	}
	want := []int{1, 2, 0}

	got := rankByElo(hs)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("rankByElo() = %v, want %v (descending Elo)", got, want)
	}
}

func TestProximityGraph(t *testing.T) {
	// h0 与 h1 文本相同（高相似），h2 完全不同；h1 是较新的相似假设。
	hs := []Hypothesis{
		{ID: "H0", Text: "因果机制 可测量 中介变量", Elo: 1300, BornRound: 0},
		{ID: "H1", Text: "因果机制 可测量 中介变量", Elo: 1200, BornRound: 3},
		{ID: "H2", Text: "蓝色 天空 海洋 岩石", Elo: 1200, BornRound: 0},
	}

	g := buildProximityGraph(hs, 0.3)
	hasEdge := func(a, b int) bool {
		for _, e := range g.Edges {
			if (e[0] == a && e[1] == b) || (e[0] == b && e[1] == a) {
				return true
			}
		}
		return false
	}
	if !hasEdge(0, 1) {
		t.Errorf("expected edge between similar hypotheses 0 and 1, got edges=%v", g.Edges)
	}
	if hasEdge(0, 2) || hasEdge(1, 2) {
		t.Errorf("unexpected edge involving dissimilar hypothesis 2, got edges=%v", g.Edges)
	}

	markDuplicates(hs, g, 0.5)
	if !hs[1].Duplicate {
		t.Errorf("newer similar hypothesis (index 1) should be marked Duplicate")
	}
	if hs[0].Duplicate {
		t.Errorf("older similar hypothesis (index 0) should not be marked Duplicate")
	}
	if hs[2].Duplicate {
		t.Errorf("dissimilar hypothesis (index 2) should not be marked Duplicate")
	}
}
