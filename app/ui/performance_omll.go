//go:build windows || darwin

package ui

import (
	"time"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/app/store"
	"github.com/ollama/ollama/app/ui/responses"
)

type chatPerformance struct {
	started      time.Time
	firstTokenMs *float64
	final        *store.MessagePerformance
	activity     responses.InferenceActivity
	lastEvent    time.Time
}

func milliseconds(d time.Duration) float64 {
	return float64(d) / float64(time.Millisecond)
}

func (p *chatPerformance) observe(res api.ChatResponse, live bool) bool {
	now := time.Now()
	if p.firstTokenMs == nil && (res.Message.Content != "" || res.Message.Thinking != "" || len(res.Message.ToolCalls) > 0) {
		elapsed := milliseconds(now.Sub(p.started))
		p.firstTokenMs = &elapsed
	}
	if res.Done {
		p.final = &store.MessagePerformance{
			PromptTokens:       res.PromptEvalCount,
			CachedPromptTokens: res.PromptEvalCachedCount,
			GeneratedTokens:    res.EvalCount,
			PromptMs:           milliseconds(res.PromptEvalDuration),
			GenerationMs:       milliseconds(res.EvalDuration),
			FirstTokenMs:       p.firstTokenMs,
			LoadMs:             milliseconds(res.LoadDuration),
			TotalMs:            milliseconds(now.Sub(p.started)),
		}
	}
	if !live || res.Done {
		return false
	}

	previous := p.activity.Phase
	if progress := res.Progress; progress != nil {
		p.activity = responses.InferenceActivity{
			Phase:      progress.Phase,
			Tokens:     progress.Tokens,
			Total:      progress.Total,
			Cached:     progress.Cached,
			DurationMs: milliseconds(progress.Duration),
		}
		if previous == "reasoning" && progress.Phase == "decode" {
			p.activity.Phase = previous
		}
	}
	switch {
	case len(res.Message.ToolCalls) > 0:
		p.activity = responses.InferenceActivity{Phase: "tools"}
	case res.Message.Content != "" || res.Message.Thinking != "":
		if p.activity.Phase == "waiting" || p.activity.Phase == "prefill" {
			p.activity = responses.InferenceActivity{}
		}
		if res.Message.Thinking != "" && res.Message.Content == "" {
			p.activity.Phase = "reasoning"
		} else {
			p.activity.Phase = "decode"
		}
	}
	if p.activity.Phase == previous && (res.Progress == nil || now.Sub(p.lastEvent) < 250*time.Millisecond) {
		return false
	}
	p.lastEvent = now
	return true
}
