package main

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestMemoryRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	store := NewMemoryStore(path)

	want := &ContextState{
		Goal:              "研究 X 的因果机制",
		ScientistFeedback: "请补充对照组与量化指标",
		Round:             3,
		Hypotheses: []Hypothesis{
			{
				ID: "H1", Text: "假设一", Source: "generation",
				Elo: 1250.5, Matches: 2, Wins: 1, BornRound: 0,
				Reviews:   []Review{{Kind: "initial review", Verdict: "positive", Critique: "可行"}},
				Duplicate: false,
			},
			{
				ID: "E1", Text: "假设二", Source: "evolution",
				Elo: 1180.25, Matches: 3, Wins: 2, BornRound: 1,
				Reviews:   nil,
				Duplicate: true,
			},
		},
		MetaReviews: []MetaReview{{Round: 1, Critique: "需要量化指标"}},
		Stats: Stats{
			TotalGenerated: 5,
			TotalMatches:   6,
			TotalReviews:   2,
			AvgElo:         1215.3,
			GenAvgElo:      1220.1,
			EvolAvgElo:     1180.25,
		},
	}

	if err := store.Save(want); err != nil {
		t.Fatalf("Save() error: %v", err)
	}
	got, err := store.Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Load() after Save() mismatch:\n got = %+v\nwant = %+v", got, want)
	}
}

func TestMemoryNotExist(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "state.json")
	store := NewMemoryStore(path)

	got, err := store.Load()
	if err != nil {
		t.Fatalf("Load() on missing path error: %v", err)
	}
	if !reflect.DeepEqual(got, &ContextState{}) {
		t.Errorf("Load() on missing path = %+v, want empty ContextState", got)
	}
}
