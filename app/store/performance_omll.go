//go:build windows || darwin

package store

import (
	"encoding/json"
	"fmt"
)

type MessagePerformance struct {
	PromptTokens       int      `json:"promptTokens,omitempty"`
	CachedPromptTokens *int     `json:"cachedPromptTokens,omitempty" ts_type:"number"`
	GeneratedTokens    int      `json:"generatedTokens,omitempty"`
	PromptMs           float64  `json:"promptMs,omitempty"`
	GenerationMs       float64  `json:"generationMs,omitempty"`
	FirstTokenMs       *float64 `json:"firstTokenMs,omitempty" ts_type:"number"`
	LoadMs             float64  `json:"loadMs,omitempty"`
	TotalMs            float64  `json:"totalMs"`
}

func (db *database) omllAddPerformanceColumns() error {
	for _, stmt := range []string{
		`ALTER TABLE settings ADD COLUMN omll_hide_model_performance BOOLEAN NOT NULL DEFAULT 0`,
		`ALTER TABLE messages ADD COLUMN omll_performance TEXT NOT NULL DEFAULT ''`,
	} {
		if _, err := db.conn.Exec(stmt); err != nil && !duplicateColumnError(err) {
			return fmt.Errorf("add performance column: %w", err)
		}
	}
	return nil
}

func performanceJSON(performance *MessagePerformance) (string, error) {
	if performance == nil {
		return "", nil
	}
	data, err := json.Marshal(performance)
	return string(data), err
}

func (s *Store) SetMessagePerformance(chatID string, index int, performance *MessagePerformance) error {
	if err := s.ensureDB(); err != nil {
		return err
	}
	value, err := performanceJSON(performance)
	if err != nil {
		return err
	}
	_, err = s.db.conn.Exec(`
		UPDATE messages SET omll_performance = ?
		WHERE role = 'assistant' AND id = (
			SELECT id FROM messages WHERE chat_id = ? ORDER BY id LIMIT 1 OFFSET ?
		)
	`, value, chatID, index)
	return err
}
