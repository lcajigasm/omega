package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/lcajigasm/omega/internal/agent"
	"github.com/lcajigasm/omega/internal/netdiag"
	"github.com/lcajigasm/omega/internal/secscan"
	"github.com/lcajigasm/omega/internal/ui"
)

const fakeReportKey = "sk-proj-syntheticOnly1234567890"
const fakeReportURL = "https://tester:syntheticPass@proxy.invalid/?token=syntheticQuery"
const fakeReportError = "provider refused Authorization: Bearer syntheticBearer"

func checkPrivateReport(t *testing.T, out string) {
	t.Helper()
	if out == "" {
		t.Fatal("empty report")
	}
	for _, s := range []string{"syntheticOnly", "syntheticPass", "syntheticQuery", "syntheticBearer"} {
		if strings.Contains(out, s) {
			t.Errorf("credential %q appeared in report %q", s, out)
		}
	}
}

func TestPrivateReports(t *testing.T) {
	path := "/tmp/" + fakeReportKey + "/history"
	scan := secscan.SecretScan{Scanned: []string{path}, Findings: []secscan.SecretFinding{{File: path, Snippet: fakeReportError}}}
	audit := netdiag.NetworkAudit{HostsFile: path, ProxyEnv: map[string]string{"HTTPS_PROXY": fakeReportURL}, Warnings: []string{fakeReportError}}
	h := history{Runs: []logEntry{{Task: fakeReportKey, Path: path}}, Notes: []note{{Text: fakeReportURL}}}
	var b bytes.Buffer
	for name, render := range map[string]func(){
		"doctor":  func() { doctorLine(&b, ui.MarkErr, fakeReportError); doctorLine(&b, ui.MarkOK, path) },
		"audit":   func() { writeSecrets(&b, scan) },
		"ssh":     func() { writeSSHAudit(&b, []secscan.SSHFinding{{Path: path, Issue: fakeReportError}}) },
		"net":     func() { writeNetAudit(&b, &audit) },
		"ping":    func() { writePing(&b, []netdiag.RegistryPing{{URL: fakeReportURL, Error: fakeReportError}}) },
		"history": func() { writeHistory(&b, h, time.Time{}) },
	} {
		t.Run(name, func(t *testing.T) { b.Reset(); render(); checkPrivateReport(t, b.String()) })
	}
	for _, v := range []any{scan, audit, h, h.Runs} {
		b.Reset()
		if err := writeJSON(&b, v); err != nil {
			t.Fatal(err)
		}
		if !json.Valid(b.Bytes()) {
			t.Fatal(b.String())
		}
		checkPrivateReport(t, b.String())
	}
	_, err := parseSince(fakeReportKey, time.Time{})
	if err == nil {
		t.Fatal("accepted invalid date")
	}
	checkPrivateReport(t, err.Error())
}

func TestPrivateLogView(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	dir := agent.RunsDir()
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "2024-01-01_000000.log"), []byte("$ curl "+fakeReportURL+"\n  "+fakeReportError+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	for _, tools := range []bool{false, true} {
		b.Reset()
		if err := writeLogView(&b, "", tools); err != nil {
			t.Fatal(err)
		}
		checkPrivateReport(t, b.String())
		if !strings.Contains(b.String(), "proxy.invalid") {
			t.Fatal(b.String())
		}
	}
	err := writeLogView(&b, fakeReportKey, false)
	if err == nil {
		t.Fatal("missing log succeeded")
	}
	checkPrivateReport(t, err.Error())
}

func TestPrivateMCPResponses(t *testing.T) {
	for _, fail := range []bool{false, true} {
		tool := mcpTool{Name: "fixture", InputSchema: schema(map[string]any{}), call: func(context.Context, map[string]any) (string, error) {
			if fail {
				return "", errors.New(fakeReportError)
			}
			return fakeReportURL, nil
		}}
		req := rpcRequest{Method: "tools/call", Params: json.RawMessage(`{"name":"fixture","arguments":{}}`)}
		resp := mcpReply(context.Background(), req, nil, map[string]mcpTool{tool.Name: tool})
		if resp.Error != nil || resp.Result.(map[string]any)["isError"] != fail {
			t.Fatal(resp)
		}
		data, err := json.Marshal(resp)
		if err != nil {
			t.Fatal(err)
		}
		checkPrivateReport(t, string(data))
	}
	for _, req := range []rpcRequest{{Method: fakeReportKey}, {Method: "tools/call", Params: json.RawMessage(`{"name":"` + fakeReportKey + `"}`)}} {
		resp := mcpReply(context.Background(), req, nil, nil)
		if resp.Error == nil {
			t.Fatal(resp)
		}
		checkPrivateReport(t, resp.Error.Message)
	}
}

func TestPrivateReportPathErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), fakeReportKey)
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_STATE_HOME", path)
	for _, cmd := range []*cobra.Command{logsCmd(), historyCmd()} {
		var b bytes.Buffer
		cmd.SetOut(&b)
		cmd.SetErr(&b)
		cmd.SetArgs([]string{})
		err := cmd.Execute()
		if err == nil {
			t.Fatal("accepted file as state directory")
		}
		checkPrivateReport(t, b.String()+err.Error())
		var pe *os.PathError
		if !errors.As(err, &pe) {
			t.Fatalf("lost error cause: %v", err)
		}
	}
}

func TestPrivateDoctorProviderFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Key") != fakeReportKey {
			t.Error("expected fixture key")
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"type":"error","error":{"type":"invalid_request_error","message":"` + fakeReportError + " " + fakeReportKey + `"}}`))
	}))
	defer srv.Close()
	writeDoctorConfig(t, "provider = \"anthropic\"\n[providers.anthropic]\nbase_url = \""+srv.URL+"\"\n")
	stubKey(t, fakeReportKey, nil)
	out, err := runDoctorOut(t)
	if err == nil {
		t.Fatal("provider failure ignored")
	}
	checkPrivateReport(t, out+err.Error())
}
