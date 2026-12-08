package cli

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"strings"
	"sync/atomic"
	"time"
)

// The budgets of a local probe. Connecting is quick when something listens
// and refused at once when nothing does, so the dial budget stays short. The
// answer can take much longer: a local proxy in front of a remote model
// spends most of a second on the round trip to its upstream (#54).
var (
	localDialBudget  = time.Second
	localProbeBudget = 3 * time.Second
)

// isLoopbackURL reports whether raw points to localhost / loopback.
func isLoopbackURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	h := strings.ToLower(u.Hostname())
	if h == "localhost" || h == "127.0.0.1" || h == "::1" || h == "0.0.0.0" {
		return true
	}
	if ip := net.ParseIP(h); ip != nil {
		return ip.IsLoopback()
	}
	return false
}

// localModels probes a local OpenAI-compatible /models endpoint.
func localModels(base string) (ids []string, up bool) {
	return localModelsAuth(base, "")
}

// localModelsAuth probes an OpenAI-compatible /models endpoint, sending an
// optional Bearer token when apiKey is non-empty.
func localModelsAuth(base, apiKey string) (ids []string, up bool) {
	ctx, cancel := context.WithTimeout(context.Background(), localProbeBudget)
	defer cancel()
	var sent atomic.Bool
	trace := &httptrace.ClientTrace{WroteRequest: func(i httptrace.WroteRequestInfo) {
		if i.Err == nil {
			sent.Store(true)
		}
	}}
	req, err := http.NewRequestWithContext(httptrace.WithClientTrace(ctx, trace), http.MethodGet, strings.TrimRight(base, "/")+"/models", nil)
	if err != nil {
		return nil, false
	}
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	tr := &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		DialContext:         (&net.Dialer{Timeout: localDialBudget}).DialContext,
		TLSHandshakeTimeout: localDialBudget,
	}
	defer tr.CloseIdleConnections()
	resp, err := (&http.Client{Transport: tr}).Do(req)
	if err != nil {
		return nil, sent.Load() && ctx.Err() != nil
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 500 {
		return nil, false
	}
	if resp.StatusCode >= 400 {
		return nil, true
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, true
	}
	var out struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if json.Unmarshal(body, &out) != nil {
		return nil, true
	}
	for _, m := range out.Data {
		if id := strings.TrimSpace(m.ID); id != "" {
			ids = append(ids, id)
		}
	}
	return ids, true
}
