//go:build windows || darwin

package ui

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/app/store"
	"github.com/ollama/ollama/app/ui/responses"
	"github.com/stretchr/testify/require"
)

func TestChatModelPerformance(t *testing.T) {
	testStore := &store.Store{DBPath: filepath.Join(t.TempDir(), "db.sqlite")}
	t.Cleanup(func() { testStore.Close() })
	t.Setenv("OLLAMA_MODELS", t.TempDir())
	restarts := 0
	handler := (&Server{Store: testStore, Dev: true, Restart: func() { restarts++ }}).Handler()
	requests := make(chan api.ChatRequest, 2)
	inference := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		out := json.NewEncoder(w)
		switch r.URL.Path {
		case "/api/show":
			out.Encode(api.ShowResponse{})
		case "/api/chat":
			var request api.ChatRequest
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Error(err)
				http.Error(w, "bad chat request", http.StatusBadRequest)
				return
			}
			requests <- request
			if request.Progress {
				out.Encode(api.ChatResponse{Progress: &api.InferenceProgress{
					Phase: "prefill", Tokens: 128, Total: 256, Cached: 64, Duration: 500 * time.Millisecond,
				}})
				out.Encode(api.ChatResponse{Progress: &api.InferenceProgress{
					Phase: "decode", Tokens: 1, Duration: 10 * time.Millisecond,
				}, Message: api.Message{Thinking: "Think"}})
			}
			out.Encode(api.ChatResponse{Message: api.Message{Content: "Answer"}})
			cached := 64
			out.Encode(api.ChatResponse{Done: true, Metrics: api.Metrics{
				PromptEvalCount: 256, PromptEvalCachedCount: &cached, EvalCount: 10,
				PromptEvalDuration: 700 * time.Millisecond, EvalDuration: 200 * time.Millisecond,
			}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer inference.Close()
	t.Setenv("OLLAMA_HOST", inference.URL)

	call := func(method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		return w
	}
	for _, hide := range []bool{false, true} {
		var current responses.SettingsResponse
		require.NoError(t, json.NewDecoder(call(http.MethodGet, "/api/v1/settings", "").Body).Decode(&current))
		current.Settings.HideModelPerformance = hide
		settings, err := json.Marshal(current.Settings)
		require.NoError(t, err)
		call(http.MethodPost, "/api/v1/settings", string(settings))
		require.Zero(t, restarts)
		w := call(http.MethodPost, "/api/v1/chat/new", `{"model":"test","prompt":"Prompt"}`)
		select {
		case request := <-requests:
			require.Equal(t, !hide, request.Progress)
		default:
			t.Fatal("chat never reached the inference server")
		}
		decoder := json.NewDecoder(w.Body)
		var chatID, terminal string
		var activities []responses.InferenceActivity
		for {
			var event struct {
				responses.ChatEvent
				Activity responses.InferenceActivity `json:"activity"`
			}
			if err := decoder.Decode(&event); errors.Is(err, io.EOF) {
				break
			} else {
				require.NoError(t, err)
			}
			if event.ChatID != nil {
				chatID = *event.ChatID
			}
			if event.EventName == "performance" {
				activities = append(activities, event.Activity)
			}
			terminal = event.EventName
		}
		require.Equal(t, "done", terminal)
		require.NotEmpty(t, chatID)
		if hide {
			require.Empty(t, activities)
		} else {
			require.Equal(t, []responses.InferenceActivity{
				{Phase: "waiting"},
				{Phase: "prefill", Tokens: 128, Total: 256, Cached: 64, DurationMs: 500},
				{Phase: "reasoning", Tokens: 1, DurationMs: 10},
				{Phase: "decode", Tokens: 1, DurationMs: 10},
			}, activities)
		}
		details := call(http.MethodGet, "/api/v1/chat/"+chatID, "")
		var saved responses.ChatResponse
		require.NoError(t, json.NewDecoder(details.Body).Decode(&saved))
		require.Len(t, saved.Chat.Messages, 2)
		require.Nil(t, saved.Chat.Messages[0].Performance)
		answer := saved.Chat.Messages[1]
		require.Equal(t, "Answer", answer.Content)
		require.NotNil(t, answer.Performance)
		require.NotNil(t, answer.Performance.FirstTokenMs)
		require.NotNil(t, answer.Performance.CachedPromptTokens)
		require.Equal(t, 64, *answer.Performance.CachedPromptTokens)
		require.Equal(t, 256, answer.Performance.PromptTokens)
		require.Equal(t, 10, answer.Performance.GeneratedTokens)
		require.Equal(t, float64(700), answer.Performance.PromptMs)
		require.Equal(t, float64(200), answer.Performance.GenerationMs)
	}
}
