package main

import (
	"math"
	"reflect"
	"testing"
)

func TestNumberedLines(t *testing.T) {
	const input = "H1: foo\nH2: bar\nbad\nE3: baz"
	tests := []struct {
		name   string
		prefix string
		want   []string
	}{
		{name: "H prefix", prefix: "H", want: []string{"foo", "bar"}},
		{name: "E prefix", prefix: "E", want: []string{"baz"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := numberedLines(input, tc.prefix)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("numberedLines(%q, %q) = %v, want %v", input, tc.prefix, got, tc.want)
			}
		})
	}
}

func TestParseReview(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		wantVerdict  string
		wantCritique string
	}{
		{
			name:         "positive verdict",
			input:        "VERDICT: positive\nCRITIQUE: 缺少对照实验",
			wantVerdict:  "positive",
			wantCritique: "缺少对照实验",
		},
		{
			name:         "default neutral",
			input:        "CRITIQUE: 需要量化指标",
			wantVerdict:  "neutral",
			wantCritique: "需要量化指标",
		},
		{
			name:         "negative verdict with multiple critiques",
			input:        "VERDICT: negative\nCRITIQUE: 逻辑跳跃\nCRITIQUE: 缺乏证据",
			wantVerdict:  "negative",
			wantCritique: "逻辑跳跃缺乏证据",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := parseReview(tc.input)
			if got.Verdict != tc.wantVerdict {
				t.Errorf("Verdict = %q, want %q", got.Verdict, tc.wantVerdict)
			}
			if got.Critique != tc.wantCritique {
				t.Errorf("Critique = %q, want %q", got.Critique, tc.wantCritique)
			}
		})
	}
}

func TestProximity(t *testing.T) {
	tests := []struct {
		name string
		a, b string
		want float64
	}{
		{name: "identical", a: "alpha beta", b: "alpha beta", want: 1},
		{name: "disjoint english", a: "alpha beta", b: "gamma delta", want: 0},
		{name: "disjoint chinese", a: "因果机制 中介变量", b: "蓝色 天空 岩石", want: 0},
		{name: "partial overlap", a: "a b c", b: "a b d", want: 0.5},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ab := proximity(tc.a, tc.b)
			if math.Abs(ab-tc.want) > 1e-9 {
				t.Errorf("proximity(%q, %q) = %v, want %v", tc.a, tc.b, ab, tc.want)
			}
			if ba := proximity(tc.b, tc.a); math.Abs(ba-ab) > 1e-9 {
				t.Errorf("proximity not symmetric: (%q,%q)=%v but (%q,%q)=%v", tc.a, tc.b, ab, tc.b, tc.a, ba)
			}
		})
	}
}

func TestTokens(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  map[string]bool
	}{
		{
			name:  "english punctuation",
			input: "Hello, world? Again",
			want:  map[string]bool{"hello": true, "world": true, "again": true},
		},
		{
			name:  "chinese punctuation",
			input: "你好，世界。再次、相遇？",
			want:  map[string]bool{"你好": true, "世界": true, "再次": true, "相遇": true},
		},
		{
			name:  "mixed punctuation",
			input: "Hello, world，你好。世界",
			want:  map[string]bool{"hello": true, "world": true, "你好": true, "世界": true},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := tokens(tc.input)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("tokens(%q) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}
