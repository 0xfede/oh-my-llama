//go:build windows || darwin

package ui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/app/store"
	"github.com/ollama/ollama/app/ui/responses"
	"github.com/ollama/ollama/types/model"
	"github.com/stretchr/testify/require"
)

func TestChatThinkingPreference(t *testing.T) {
	testStore := &store.Store{DBPath: filepath.Join(t.TempDir(), "db.sqlite")}
	t.Cleanup(func() { testStore.Close() })
	handler := (&Server{Store: testStore, Dev: true}).Handler()
	const qwen = "qwen4:35b-a3b-nvfp4"
	requests := make(chan api.ChatRequest, 4)
	inference := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/show":
			json.NewEncoder(w).Encode(api.ShowResponse{
				Capabilities: []model.Capability{model.CapabilityThinking},
				Thinking:     &model.Thinking{Values: []any{false, "low", "high", "xhigh"}, Default: "high"},
			})
		case "/api/chat":
			var request api.ChatRequest
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Error(err)
				http.Error(w, "bad chat request", http.StatusBadRequest)
				return
			}
			requests <- request
			json.NewEncoder(w).Encode(api.ChatResponse{Done: true})
		default:
			http.NotFound(w, r)
		}
	}))
	defer inference.Close()
	t.Setenv("OLLAMA_HOST", inference.URL)

	call := func(method, path, body string, status int) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		require.Equal(t, status, w.Code, w.Body.String())
		return w
	}
	forwarded := func() *api.ThinkValue {
		t.Helper()
		select {
		case request := <-requests:
			return request.Think
		default:
			t.Fatal("chat never reached the inference server")
			return nil
		}
	}

	w := call(http.MethodPost, "/api/v1/chat/new", `{"model":"`+qwen+`","prompt":"First","think":"xhigh"}`, http.StatusOK)
	var event responses.ChatEvent
	require.NoError(t, json.NewDecoder(w.Body).Decode(&event))
	require.Equal(t, "chat_created", event.EventName)
	require.NotNil(t, event.ChatID)
	require.Equal(t, &api.ThinkValue{Value: "xhigh"}, forwarded())

	path := "/api/v1/chat/" + *event.ChatID
	stale, err := testStore.Chat(*event.ChatID)
	require.NoError(t, err)
	require.Equal(t, "xhigh", stale.Thinking[qwen])
	call(http.MethodPut, path+"/thinking", `{"model":"`+qwen+`","think":false}`, http.StatusNoContent)
	require.NoError(t, testStore.SetChat(*stale))

	w = call(http.MethodGet, path, "", http.StatusOK)
	var saved responses.ChatResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&saved))
	require.Equal(t, false, saved.Chat.Thinking[qwen])
	call(http.MethodPost, path, `{"model":"`+qwen+`","prompt":"Again"}`, http.StatusOK)
	require.Equal(t, &api.ThinkValue{Value: false}, forwarded())
	call(http.MethodPost, path, `{"model":"another-model","prompt":"Switch model"}`, http.StatusOK)
	require.Nil(t, forwarded())
	call(http.MethodPost, "/api/v1/chat/new", `{"model":"`+qwen+`","prompt":"New chat"}`, http.StatusOK)
	require.Nil(t, forwarded())
}
