package main

import (
	"context"
	"strings"
	"testing"
)

func TestMockComplete(t *testing.T) {
	roles := []string{
		"GENERATION",
		"REFLECTION",
		"RANKING",
		"EVOLUTION",
		"METAREVIEW",
		"PROXIMITY",
	}
	const user = "GOAL: 研究 X 的因果机制\nA 的 Elo=1300，B 的 Elo=1200"

	m := &MockLLM{}
	ctx := context.Background()
	for _, role := range roles {
		t.Run(role, func(t *testing.T) {
			system := "ROLE:" + role + "\n你是 Co-Scientist 的助手。"
			got, err := m.Complete(ctx, system, user)
			if err != nil {
				t.Fatalf("Complete(ROLE:%s) error: %v", role, err)
			}
			if strings.TrimSpace(got) == "" {
				t.Errorf("Complete(ROLE:%s) returned empty string", role)
			}
		})
	}
}

func TestMockCompleteMulti(t *testing.T) {
	m := &MockLLM{}
	ctx := context.Background()
	system := "ROLE:REFLECTION\n你是评审助手。"
	turns := []Turn{
		{Role: "user", Content: "GOAL: 研究 X 的因果机制"},
		{Role: "assistant", Content: "H1: 假设一"},
		{Role: "user", Content: "请反思上述假设并给出评审意见"},
	}

	got, err := m.CompleteMulti(ctx, system, turns)
	if err != nil {
		t.Fatalf("CompleteMulti() error: %v", err)
	}
	if strings.TrimSpace(got) == "" {
		t.Errorf("CompleteMulti() returned empty string")
	}
}
