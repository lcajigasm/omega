package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/lcajigasm/omega/internal/i18n"
)

// openAICompat speaks the Chat Completions wire format, shared by OpenAI,
// OpenRouter and OpenCode Zen's OpenAI-compatible models.
type openAICompat struct {
	name      string
	opts      Options
	http      *http.Client
	modelsURL string
	// after waits out a retry. Tests replace it; nil uses time.After.
	after func(time.Duration) <-chan time.Time
}

// maxResponse bounds what omega reads of one answer of a provider: a
// server that never stops sending would otherwise fill the memory.
const maxResponse = 32 << 20

func newOpenAICompat(name string, opts Options) *openAICompat {
	opts.BaseURL = strings.TrimRight(opts.BaseURL, "/")
	return &openAICompat{name: name, opts: opts, http: &http.Client{Timeout: requestTimeout}}
}

func (p *openAICompat) Name() string { return p.name }

func (p *openAICompat) headers(req *http.Request) {
	if p.opts.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+p.opts.APIKey)
	}
	req.Header.Set("Content-Type", "application/json")
	if p.name == "openrouter" {
		req.Header.Set("HTTP-Referer", "https://github.com/lcajigasm/omega")
		req.Header.Set("X-Title", "omega")
	}
}

func (p *openAICompat) Models(ctx context.Context) ([]string, error) {
	url := p.modelsURL
	if url == "" {
		url = p.opts.BaseURL + "/models"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	p.headers(req)
	resp, err := p.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxResponse))
	if resp.StatusCode != http.StatusOK {
		return nil, apiError(resp.StatusCode, body)
	}
	var out struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
		Models []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("invalid models response: %w", err)
	}
	ids := make([]string, 0, len(out.Data)+len(out.Models))
	for _, m := range out.Data {
		ids = append(ids, m.ID)
	}
	if len(ids) == 0 {
		for _, m := range out.Models {
			if m.ID != "" {
				ids = append(ids, m.ID)
			} else if m.Name != "" {
				ids = append(ids, m.Name)
			}
		}
	}
	return sortedUnique(ids), nil
}

func (p *openAICompat) verify(ctx context.Context) error {
	if p.name != "openrouter" {
		_, err := p.Models(ctx)
		return err
	}
	// OpenRouter lists models without auth; ask about the key itself.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.opts.BaseURL+"/key", nil)
	if err != nil {
		return err
	}
	p.headers(req)
	resp, err := p.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxResponse))
	if resp.StatusCode != http.StatusOK {
		return apiError(resp.StatusCode, body)
	}
	return nil
}

func (p *openAICompat) NewChat(model, system string, tools []ToolSpec) Chat {
	c := &openAIChat{p: p, model: model}
	c.messages = append(c.messages, map[string]any{"role": "system", "content": system})
	for _, t := range tools {
		params := map[string]any{"type": "object", "properties": t.Properties}
		if len(t.Required) > 0 {
			params["required"] = t.Required
		}
		c.tools = append(c.tools, map[string]any{
			"type": "function",
			"function": map[string]any{
				"name":        t.Name,
				"description": t.Description,
				"parameters":  params,
			},
		})
	}
	return c
}

func (c *openAIChat) SetModel(model string) { c.model = model }

type openAIChat struct {
	p        *openAICompat
	model    string
	messages []any
	tools    []any
}

type oaToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type oaResponse struct {
	Choices []struct {
		Message      json.RawMessage `json:"message"`
		FinishReason string          `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens        int64 `json:"prompt_tokens"`
		CompletionTokens    int64 `json:"completion_tokens"`
		PromptTokensDetails struct {
			// CachedTokens of the prompt were read from the cache. OpenRouter
			// adds CacheWriteTokens, written to it. Both are counted in
			// prompt_tokens.
			CachedTokens     int64 `json:"cached_tokens"`
			CacheWriteTokens int64 `json:"cache_write_tokens"`
		} `json:"prompt_tokens_details"`
	} `json:"usage"`
}

// usage splits the prompt into uncached, read and written tokens.
func (r oaResponse) usage() Usage {
	u := r.Usage
	read, write := u.PromptTokensDetails.CachedTokens, u.PromptTokensDetails.CacheWriteTokens
	in := u.PromptTokens - read - write
	if in < 0 {
		in = 0
	}
	return Usage{InputTokens: in, OutputTokens: u.CompletionTokens, CacheRead: read, CacheWrite: write}
}

// cachesExplicitly reports a model that caches only where the request says
// so: Claude through OpenRouter. OpenAI's own models cache by themselves.
func (c *openAIChat) cachesExplicitly() bool {
	return c.p.name == "openrouter" && strings.HasPrefix(strings.ToLower(c.model), "anthropic/")
}

// withCacheControl returns the messages to send with two cache breakpoints,
// in OpenRouter's format (a text part with "cache_control": {"type":
// "ephemeral"}): on the system prompt, and on the last message, so each
// turn reads the history the turn before wrote. The history itself is left
// as it is.
func withCacheControl(msgs []any) []any {
	out := append([]any(nil), msgs...)
	mark := func(i int) {
		m, ok := out[i].(map[string]any)
		if !ok {
			return
		}
		text, ok := m["content"].(string)
		if !ok || text == "" {
			return
		}
		cp := make(map[string]any, len(m))
		for k, v := range m {
			cp[k] = v
		}
		cp["content"] = []any{map[string]any{"type": "text", "text": text, "cache_control": map[string]any{"type": "ephemeral"}}}
		out[i] = cp
	}
	if len(out) > 0 {
		if m, ok := out[0].(map[string]any); ok && m["role"] == "system" {
			mark(0)
		}
	}
	// The last user message: tool results stay plain strings, the shape
	// every OpenAI-compatible endpoint takes for them.
	for i := len(out) - 1; i > 0; i-- {
		if m, ok := out[i].(map[string]any); ok && m["role"] == "user" {
			mark(i)
			break
		}
	}
	return out
}

func (c *openAIChat) Send(ctx context.Context, text string, results []ToolResult) (*Reply, error) {
	added := 0
	for _, r := range results {
		content := r.Content
		if r.IsError {
			content = "ERROR: " + content
		}
		c.messages = append(c.messages, map[string]any{"role": "tool", "tool_call_id": r.CallID, "content": resultText(content)})
		added++
	}
	if text != "" {
		c.messages = append(c.messages, map[string]any{"role": "user", "content": text})
		added++
	}

	msgs := c.messages
	if c.cachesExplicitly() {
		msgs = withCacheControl(msgs)
	}
	body := map[string]any{"model": c.model, "messages": msgs}
	// Even the first turn can contain local context. Keep the same privacy
	// filter on retries and let OpenRouter rank eligible endpoints by price.
	if c.p.name == "openrouter" {
		body["provider"] = map[string]any{"sort": "price", "zdr": true}
	}
	if len(c.tools) > 0 {
		body["tools"] = c.tools
	}
	raw, err := c.post(ctx, body)
	if err != nil {
		c.messages = c.messages[:len(c.messages)-added]
		return nil, err
	}

	// A reply that cannot be read is a failed send like any other: the
	// messages go back, so a retry does not send them twice.
	rollback := func(err error) (*Reply, error) {
		c.messages = c.messages[:len(c.messages)-added]
		return nil, err
	}
	var resp oaResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return rollback(fmt.Errorf("invalid response: %w", err))
	}
	if len(resp.Choices) == 0 {
		return rollback(fmt.Errorf("empty response: %s", truncate(string(raw), 300)))
	}
	choice := resp.Choices[0]
	var msg struct {
		Content   *string      `json:"content"`
		Refusal   *string      `json:"refusal"`
		ToolCalls []oaToolCall `json:"tool_calls"`
	}
	if err := json.Unmarshal(choice.Message, &msg); err != nil {
		return rollback(fmt.Errorf("invalid message: %w", err))
	}
	truncated := choice.FinishReason == "length"

	// Keep only the fields every compatible API accepts back in history.
	hist := map[string]any{"role": "assistant", "content": msg.Content}
	switch {
	case truncated:
		// The tool calls of a reply cut by length are not run, so no
		// result will follow them: kept in history, every later request
		// is refused for the missing tool messages.
		text := "[response truncated by length]"
		if msg.Content != nil && strings.TrimSpace(*msg.Content) != "" {
			text = *msg.Content
		}
		hist["content"] = text
	case len(msg.ToolCalls) > 0:
		hist["tool_calls"] = msg.ToolCalls
	case msg.Content == nil || strings.TrimSpace(*msg.Content) == "":
		// Nothing said and nothing called: an assistant message without
		// content is refused when it comes back in the history.
		text := emptyReply
		if msg.Refusal != nil && strings.TrimSpace(*msg.Refusal) != "" {
			text = *msg.Refusal
		}
		hist["content"] = text
	}
	c.messages = append(c.messages, hist)

	reply := &Reply{Usage: resp.usage()}
	if msg.Content != nil {
		reply.Text = *msg.Content
	}
	if msg.Refusal != nil && *msg.Refusal != "" {
		reply.Refused = true
		reply.Text = *msg.Refusal
		return reply, nil
	}
	for _, tc := range msg.ToolCalls {
		args := tc.Function.Arguments
		if strings.TrimSpace(args) == "" {
			args = "{}"
		}
		reply.Calls = append(reply.Calls, ToolCall{ID: tc.ID, Name: tc.Function.Name, Input: json.RawMessage(args)})
	}
	if truncated {
		reply.Calls = nil
		reply.Truncated = true
		reply.Text += "\n[response truncated by length]"
	}
	return reply, nil
}

// Compact shortens the tool results of all but the last few turns.
func (c *openAIChat) Compact() int {
	// The turns are counted back from the end by the assistant messages
	// that called tools; what comes before the last keepTurns of them is old.
	old, turns := 0, 0
	for i := len(c.messages) - 1; i >= 0 && turns < keepTurns; i-- {
		if m, ok := c.messages[i].(map[string]any); ok && m["role"] == "assistant" && m["tool_calls"] != nil {
			turns++
			old = i
		}
	}
	if turns < keepTurns {
		return 0
	}
	n := 0
	for _, raw := range c.messages[:old] {
		m, ok := raw.(map[string]any)
		if !ok || m["role"] != "tool" {
			continue
		}
		if text, _ := m["content"].(string); len(text) > len(Omitted) {
			m["content"] = Omitted
			n++
		}
	}
	return n
}

func (c *openAIChat) post(ctx context.Context, body map[string]any) ([]byte, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	var lastErr error
	var retryAfter string
	for attempt := 0; attempt < 4; attempt++ {
		if attempt > 0 {
			if err := pause(ctx, c.p.after, retryWait(attempt, retryAfter)); err != nil {
				return nil, err
			}
		}
		retryAfter = ""
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.p.opts.BaseURL+"/chat/completions", bytes.NewReader(payload))
		if err != nil {
			return nil, err
		}
		c.p.headers(req)
		resp, err := c.p.http.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			// The client waited its whole time limit (ten minutes): four
			// attempts would hold the run for forty.
			if timedOut(err) {
				return nil, err
			}
			lastErr = err
			continue
		}
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, maxResponse))
		resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			return raw, nil
		}
		lastErr = apiError(resp.StatusCode, raw)
		if resp.StatusCode != http.StatusTooManyRequests && resp.StatusCode < 500 {
			return nil, lastErr
		}
		retryAfter = resp.Header.Get("Retry-After")
	}
	return nil, lastErr
}

func apiError(status int, body []byte) error {
	var e struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	msg := truncate(strings.TrimSpace(string(body)), 400)
	if json.Unmarshal(body, &e) == nil && e.Error.Message != "" {
		msg = e.Error.Message
	}
	hint := ""
	var base error = errors.New("request failed")
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		base = ErrUnauthorized
	}
	switch status {
	case http.StatusUnauthorized:
		hint = " (" + i18n.T("llm.invalid_key") + ")"
	case http.StatusNotFound:
		hint = " (" + i18n.T("llm.not_found") + ")"
	case http.StatusTooManyRequests:
		hint = " (" + i18n.T("llm.rate_limit") + ")"
	}
	return fmt.Errorf("%w: HTTP %d%s: %s", base, status, hint, msg)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
