package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// MemoryStore 对应论文 persistent context memory：存/取状态，支持失败重启。
type MemoryStore struct{ Path string }

func NewMemoryStore(path string) *MemoryStore { return &MemoryStore{Path: path} }

func (m *MemoryStore) Load() (*ContextState, error) {
	data, err := os.ReadFile(m.Path)
	if os.IsNotExist(err) {
		return &ContextState{}, nil
	}
	if err != nil {
		return nil, err
	}
	var s ContextState
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

func (m *MemoryStore) Save(s *ContextState) error {
	if dir := filepath.Dir(m.Path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(m.Path, data, 0o644)
}
