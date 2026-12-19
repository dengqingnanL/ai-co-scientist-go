package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Turn 是多轮辩论中的一条消息（论文 §3.3.3 top-ranked multi-turn debate）。
type Turn struct {
	Role    string
	Content string
}

// LLM 是所有 agent 共用的推理后端接口。
// 论文用 Gemini 2.0；工程上做成 OpenAI 兼容接口，便于换后端。
type LLM interface {
	Complete(ctx context.Context, system, user string) (string, error)
	CompleteMulti(ctx context.Context, system string, turns []Turn) (string, error)
}

// OpenAIClient 走 OpenAI 兼容 /chat/completions。
type OpenAIClient struct {
	Base  string
	Key   string
	Model string
	HTTP  *http.Client
}

func NewOpenAIClient(base, key, model string) *OpenAIClient {
	return &OpenAIClient{
		Base: strings.TrimRight(base, "/"), Key: key, Model: model,
		HTTP: &http.Client{Timeout: 90 * time.Second},
	}
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
}

func (c *OpenAIClient) Complete(ctx context.Context, system, user string) (string, error) {
	return c.CompleteMulti(ctx, system, []Turn{{Role: "user", Content: user}})
}

func (c *OpenAIClient) CompleteMulti(ctx context.Context, system string, turns []Turn) (string, error) {
	recordLLMCall(system)
	dumpPrompt(system, turns)
	msgs := []chatMessage{{Role: "system", Content: system}}
	for _, t := range turns {
		msgs = append(msgs, chatMessage{Role: t.Role, Content: t.Content})
	}
	raw, err := json.Marshal(chatRequest{Model: c.Model, Messages: msgs})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.Base+"/chat/completions", bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.Key)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("llm http %d: %s", resp.StatusCode, string(data))
	}
	var out chatResponse
	if err := json.Unmarshal(data, &out); err != nil {
		return "", err
	}
	if len(out.Choices) == 0 {
		return "", fmt.Errorf("llm empty choices")
	}
	return strings.TrimSpace(out.Choices[0].Message.Content), nil
}

// MockLLM 无网络依赖，用于离线演示架构流程。
type MockLLM struct{}

func (m *MockLLM) Complete(ctx context.Context, system, user string) (string, error) {
	recordLLMCall(system)
	dumpPrompt(system, []Turn{{Role: "user", Content: user}})
	return mockReply(system, user), nil
}

func (m *MockLLM) CompleteMulti(ctx context.Context, system string, turns []Turn) (string, error) {
	recordLLMCall(system)
	dumpPrompt(system, turns)
	user := ""
	for i := len(turns) - 1; i >= 0; i-- {
		if turns[i].Role == "user" {
			user = turns[i].Content
			break
		}
	}
	return mockReply(system, user), nil
}
