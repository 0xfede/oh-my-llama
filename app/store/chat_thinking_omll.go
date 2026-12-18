//go:build windows || darwin

package store

import (
	"encoding/json"
	"fmt"

	"github.com/ollama/ollama/app/types/not"
	"github.com/ollama/ollama/types/model"
)

func (db *database) omllAddChatThinkingColumn() error {
	_, err := db.conn.Exec(`ALTER TABLE chats ADD COLUMN omll_thinking TEXT NOT NULL DEFAULT '{}'`)
	if err != nil && !duplicateColumnError(err) {
		return fmt.Errorf("add chat thinking column: %w", err)
	}
	return nil
}

func (s *Store) SetChatThinking(chatID, modelName string, think *model.ThinkValue) error {
	if err := s.ensureDB(); err != nil {
		return err
	}
	value, err := json.Marshal(think)
	if err != nil {
		return fmt.Errorf("encode thinking value: %w", err)
	}
	result, err := s.db.conn.Exec(`
		UPDATE chats
		SET omll_thinking = json_patch(omll_thinking, json_object(?, json(?)))
		WHERE id = ?
	`, modelName, string(value), chatID)
	if err != nil {
		return fmt.Errorf("save chat thinking: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("%w: chat %s", not.Found, chatID)
	}
	return nil
}
