package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/assist"
)

func mcpSession(t *testing.T, lines ...string) []map[string]any {
	t.Helper()
	in, out := mcpPipe(t)
	var replies []map[string]any
	for _, line := range lines {
		if _, err := fmt.Fprintln(in, line); err != nil {
			t.Fatal(err)
		}
		var req rpcRequest
		if json.Unmarshal([]byte(line), &req) == nil && len(req.ID) == 0 {
			continue
		}
		var reply map[string]any
		if err := out.Decode(&reply); err != nil {
			t.Fatal(err)
		}
		replies = append(replies, reply)
	}
	return replies
}

func TestMCPHandshakeAndTools(t *testing.T) {
	r := mcpSession(t,
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"nope"}`,
	)
	if len(r) != 3 {
		t.Fatalf("%d replies, want 3 (a notification gets none)", len(r))
	}
	if v := r[0]["result"].(map[string]any)["protocolVersion"]; v != "2025-03-26" {
		t.Errorf("protocol %v: an older client's version must be kept", v)
	}
	tools := r[1]["result"].(map[string]any)["tools"].([]any)
	for _, tool := range tools {
		m := tool.(map[string]any)
		ann := m["annotations"].(map[string]any)
		name := m["name"].(string)
		writes := slices.Contains([]string{"omega_set_limit", "omega_apply_check", "omega_free_space"}, name)
		if ann["readOnlyHint"] == writes {
			t.Errorf("%s: readOnlyHint=%v", name, ann["readOnlyHint"])
		}
		if name == "omega_free_space" && ann["destructiveHint"] != true {
			t.Error("omega_free_space is not marked destructive")
		}
	}
	if r[2]["error"].(map[string]any)["code"].(float64) != -32601 {
		t.Errorf("unknown method: %v", r[2])
	}
}

func TestMCPRunsOnlyPlainOmegaCommands(t *testing.T) {
	oldScan := assistScan
	defer func() { assistScan = oldScan }()
	assistScan = func() assist.Report { return assist.Report{} }
	var ran [][]string
	old := runOmega
	defer func() { runOmega = old }()
	runOmega = func(_ context.Context, args ...string) (string, error) {
		ran = append(ran, args)
		return "ok", nil
	}
	r := mcpSession(t,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"omega_set_limit","arguments":{"check":"--yes","value":"1"}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"omega_help","arguments":{"command":"disk limits; rm -rf ~"}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"omega_set_limit","arguments":{"check":"docker.logs","value":"now"}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"omega_free_space","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"omega_set_limit","arguments":{"check":"docker.logs","value":"10m"}}}`,
	)
	for i := range 3 {
		if r[i]["result"].(map[string]any)["isError"] != true {
			t.Errorf("call %d was not refused: %v", i+1, r[i])
		}
	}
	preview := r[3]["result"].(map[string]any)["content"].([]any)[0].(map[string]any)["text"].(string)
	if !strings.Contains(preview, "preview_id: ") {
		t.Fatalf("missing preview ID in %q", preview)
	}
	want := [][]string{{"disk", "limits", "set", "docker.logs", "10m"}}
	if len(ran) != len(want) {
		t.Fatalf("ran %v, want %v", ran, want)
	}
	for i := range want {
		if !slices.Equal(ran[i], want[i]) {
			t.Errorf("ran %v, want %v", ran[i], want[i])
		}
	}
}

func TestManualSearch(t *testing.T) {
	hits := searchManual("limitar el disco de docker", 3)
	if len(hits) == 0 {
		t.Fatal("no section found")
	}
	found := false
	for _, h := range hits {
		if strings.Contains(strings.ToLower(h.body), "omega disk limits") {
			found = true
		}
	}
	if !found {
		t.Errorf("a Spanish question about Docker's disk does not reach the disk limits: %v", hits[0].heading)
	}
}

func mcpPipe(t *testing.T) (*io.PipeWriter, *json.Decoder) {
	t.Helper()
	in, w := io.Pipe()
	r, out := io.Pipe()
	done := make(chan error, 1)
	go func() { done <- serveMCP(context.Background(), in, out); out.Close() }()
	t.Cleanup(func() {
		w.Close()
		r.Close()
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(3 * time.Second):
			t.Error("server did not stop")
		}
	})
	return w, json.NewDecoder(r)
}

func TestMCPVersionsAndInvalidParams(t *testing.T) {
	for _, v := range []string{"2024-11-05", "2025-03-26", mcpProtocol, "0000", "2050-12-01"} {
		r := mcpSession(t, fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":%q}}`, v))
		want := v
		if v == "0000" || v == "2050-12-01" {
			want = mcpProtocol
		}
		if r[0]["result"].(map[string]any)["protocolVersion"] != want {
			t.Fatal(r)
		}
	}
	for _, p := range []string{`null`, `[]`, `{}`, `{"protocolVersion":42}`, `{"protocolVersion":"x","capabilities":[]}`, `{"protocolVersion":"x","clientInfo":{}}`} {
		r := mcpSession(t, `{"jsonrpc":"2.0","method":"initialize","params":[]}`, fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":%s}`, p))
		if r[0]["id"] != float64(1) || r[0]["error"].(map[string]any)["code"] != float64(-32602) {
			t.Fatal(r)
		}
	}
	for _, args := range []string{`null`, `[]`, `{"dry_run":"false"}`, `{"other":true}`} {
		r := mcpSession(t, fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"omega_free_space","arguments":%s}}`, args))
		if r[0]["error"].(map[string]any)["code"] != float64(-32602) {
			t.Fatal(r)
		}
	}
}

func TestMCPBoundedCapture(t *testing.T) {
	var out mcpOutput
	chunk := strings.Repeat("界", 8192)
	for range 1024 {
		if n, err := io.WriteString(&out, chunk); err != nil || n != len(chunk) {
			t.Fatal(n, err)
		}
	}
	if out.buf.Len() > 4*mcpMaxOutput || out.text() != strings.Repeat("界", mcpMaxOutput)+"\n… (cut)" {
		t.Fatal("unbounded or malformed output")
	}
}

func TestMCPCancelAndDisconnect(t *testing.T) {
	for _, disconnect := range []bool{false, true} {
		t.Run(fmt.Sprint(disconnect), func(t *testing.T) {
			started, stopped := make(chan struct{}), make(chan struct{})
			old := runOmega
			t.Cleanup(func() { runOmega = old })
			runOmega = func(ctx context.Context, _ ...string) (string, error) {
				close(started)
				<-ctx.Done()
				close(stopped)
				return "", ctx.Err()
			}
			w, out := mcpPipe(t)
			fmt.Fprintln(w, `{"jsonrpc":"2.0","id":"7","method":"tools/call","params":{"name":"omega_doctor"}}`)
			select {
			case <-started:
			case <-time.After(time.Second):
				t.Fatal("not started")
			}
			if disconnect {
				w.Close()
			} else {
				fmt.Fprintln(w, `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":7}}`)
				fmt.Fprintln(w, `{"jsonrpc":"2.0","id":2,"method":"ping"}`)
				var reply rpcResponse
				if err := out.Decode(&reply); err != nil || string(reply.ID) != "2" {
					t.Fatal(reply, err)
				}
				select {
				case <-stopped:
					t.Fatal("wrong ID cancelled")
				default:
				}
				fmt.Fprintln(w, `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":"7"}}`)
			}
			select {
			case <-stopped:
			case <-time.After(time.Second):
				t.Fatal("still running")
			}
		})
	}
}

func TestMCPApproval(t *testing.T) {
	old := assistScan
	defer func() { assistScan = old }()
	assistScan = func() assist.Report { return assist.Report{} }
	var a cleanupApproval
	args := map[string]any{"dry_run": false}
	if _, err := a.call(t.Context(), args); err == nil {
		t.Fatal("missing id")
	}
	if _, err := a.call(t.Context(), nil); err != nil {
		t.Fatal(err)
	}
	args["preview_id"] = a.id
	a.expires = time.Now().Add(-time.Second)
	if _, err := a.call(t.Context(), args); err == nil {
		t.Fatal("expired id")
	}
	if _, err := a.call(t.Context(), nil); err != nil {
		t.Fatal(err)
	}
	args["preview_id"] = a.id
	if _, err := a.call(t.Context(), args); err != nil {
		t.Fatal(err)
	}
	if _, err := a.call(t.Context(), args); err == nil {
		t.Fatal("replayed id")
	}
}
