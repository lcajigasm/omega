package guirpc

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lcajigasm/omega/internal/agent"
	"github.com/lcajigasm/omega/internal/cli"
	"github.com/lcajigasm/omega/internal/gui"
	"github.com/lcajigasm/omega/internal/guiapp"
	"github.com/lcajigasm/omega/internal/safety"
)

func TestInfoRoundTrip(t *testing.T) {
	cli.Init("test")
	app := guiapp.New(true)
	in := strings.NewReader(`{"kind":"req","id":1,"method":"Info","params":[]}` + "\n")
	var out bytes.Buffer
	s := &Server{App: app, In: in, Out: &out}
	if err := s.Run(); err != nil {
		t.Fatal(err)
	}
	var env Envelope
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("decode: %v\n%s", err, out.String())
	}
	if env.Kind != "res" || env.ID != 1 || env.Error != "" {
		t.Fatalf("bad response: %+v", env)
	}
	var info guiapp.Info
	if err := json.Unmarshal(env.Result, &info); err != nil {
		t.Fatal(err)
	}
	if !info.Demo {
		t.Fatal("expected demo info")
	}
	if info.Version == "" {
		t.Fatal("missing version")
	}
}

func TestMonitorRoundTrip(t *testing.T) {
	cli.Init("test")
	app := guiapp.New(true)
	in := strings.NewReader(`{"kind":"req","id":9,"method":"Monitor","params":[]}` + "\n")
	var out bytes.Buffer
	if err := (&Server{App: app, In: in, Out: &out}).Run(); err != nil {
		t.Fatal(err)
	}
	var env Envelope
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Error != "" {
		t.Fatalf("monitor error: %s", env.Error)
	}
	var m cli.Monitor
	if err := json.Unmarshal(env.Result, &m); err != nil {
		t.Fatal(err)
	}
}

func TestUnknownMethod(t *testing.T) {
	cli.Init("test")
	app := guiapp.New(true)
	in := strings.NewReader(`{"kind":"req","id":2,"method":"Nope","params":[]}` + "\n")
	var out bytes.Buffer
	if err := (&Server{App: app, In: in, Out: &out}).Run(); err != nil {
		t.Fatal(err)
	}
	var env Envelope
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Error == "" {
		t.Fatal("expected error")
	}
}

func TestRunParseError(t *testing.T) {
	cli.Init("test")
	app := guiapp.New(true)
	in := strings.NewReader("not json\n")
	var out bytes.Buffer
	err := (&Server{App: app, In: in, Out: &out}).Run()
	if err == nil || !strings.Contains(err.Error(), "parse request") {
		t.Fatalf("want parse error, got %v", err)
	}
	if out.Len() != 0 {
		t.Fatalf("unexpected output: %q", out.String())
	}
}

func TestEncodeResFailsRun(t *testing.T) {
	cli.Init("test")
	app := guiapp.New(true)
	in := strings.NewReader(`{"kind":"req","id":3,"method":"Info","params":[]}` + "\n")
	s := &Server{App: app, In: in, Out: &failWriter{}}
	err := s.Run()
	if err == nil || !strings.Contains(err.Error(), "encode response") {
		t.Fatalf("want encode response error, got %v", err)
	}
}

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestDispatchStartBadParams(t *testing.T) {
	cli.Init("test")
	app := guiapp.New(true)
	_, err := dispatch(app, "Start", json.RawMessage(`[1,2,3]`))
	if err == nil {
		t.Fatal("want Start param error")
	}
}

func TestDispatchStopNoSession(t *testing.T) {
	cli.Init("test")
	app := guiapp.New(true)
	if _, err := dispatch(app, "Stop", json.RawMessage("[]")); err != nil {
		t.Fatalf("Stop: %v", err)
	}
}

func TestDispatchConfirmPasswordNoSession(t *testing.T) {
	cli.Init("test")
	app := guiapp.New(true)
	for _, method := range []string{"Confirm", "Password"} {
		t.Run(method, func(t *testing.T) {
			params := json.RawMessage(`[1,"approve"]`)
			if method == "Password" {
				params = json.RawMessage(`[1,"secret"]`)
			}
			_, err := dispatch(app, method, params)
			if err == nil {
				t.Fatal("expected no-session error")
			}
		})
	}
}

func TestDispatchConfirmPasswordStopWithBridge(t *testing.T) {
	cli.Init("test")
	app := guiapp.New(true)
	f := &fakeAgent{events: make(chan agent.Event, 8)}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var eventsMu sync.Mutex
	var events bytes.Buffer
	emit := func(m gui.Message) {
		b, _ := json.Marshal(m)
		eventsMu.Lock()
		events.Write(b)
		events.WriteByte('\n')
		eventsMu.Unlock()
	}
	b := gui.New(ctx, f, emit)
	app.AttachSession(b, cancel)
	go b.Run()

	confirm := agent.Event{Kind: agent.EvConfirm, Tool: "run_command", Command: "rm x", Risk: safety.Dangerous, Reply: make(chan agent.Decision, 1)}
	f.events <- confirm
	waitMessage(t, &eventsMu, &events, "confirm")

	if _, err := dispatch(app, "Confirm", json.RawMessage(`[1,"deny"]`)); err != nil {
		t.Fatalf("Confirm: %v", err)
	}
	select {
	case d := <-confirm.Reply:
		if d != agent.Deny {
			t.Fatalf("got decision %v", d)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no confirm reply")
	}

	secret := make(chan string, 1)
	f.events <- agent.Event{Kind: agent.EvPassword, Text: "Password:", Secret: secret}
	waitMessage(t, &eventsMu, &events, "password")

	if _, err := dispatch(app, "Password", json.RawMessage(`[2,"hunter2"]`)); err != nil {
		t.Fatalf("Password: %v", err)
	}
	if got := <-secret; got != "hunter2" {
		t.Fatalf("password %q", got)
	}

	if _, err := dispatch(app, "Stop", json.RawMessage("[]")); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	select {
	case <-ctx.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("Stop did not cancel bridge context")
	}
}

type fakeAgent struct {
	events chan agent.Event
}

func (f *fakeAgent) Events() <-chan agent.Event { return f.events }
func (f *fakeAgent) Input() chan<- string       { return nil }
func (f *fakeAgent) Mode() agent.Mode           { return agent.ModeAsk }
func (f *fakeAgent) SetMode(agent.Mode)         {}

func waitMessage(t *testing.T, mu *sync.Mutex, buf *bytes.Buffer, kind string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		snapshot := buf.String()
		mu.Unlock()
		for _, line := range strings.Split(strings.TrimSpace(snapshot), "\n") {
			if line == "" {
				continue
			}
			var m gui.Message
			if err := json.Unmarshal([]byte(line), &m); err != nil {
				continue
			}
			if m.Kind == kind {
				return
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	mu.Lock()
	snapshot := buf.String()
	mu.Unlock()
	t.Fatalf("no %q message in\n%s", kind, snapshot)
}

func TestProtocolEncodeErrors(t *testing.T) {
	if _, err := EncodeReq(1, "Info", make(chan int)); err == nil {
		t.Fatal("EncodeReq should fail on unsupported type")
	}
	if _, err := EncodeRes(1, make(chan int), ""); err == nil {
		t.Fatal("EncodeRes should fail on unsupported type")
	}
	if _, err := EncodeEvent("omega", make(chan int)); err == nil {
		t.Fatal("EncodeEvent should fail on unsupported type")
	}
}

func TestDispatchParamsNotArray(t *testing.T) {
	cli.Init("test")
	app := guiapp.New(true)
	_, err := dispatch(app, "Info", json.RawMessage(`{"x":1}`))
	if err == nil || !strings.Contains(err.Error(), "params") {
		t.Fatalf("want params error, got %v", err)
	}
}

func TestDispatchConfirmWrongID(t *testing.T) {
	cli.Init("test")
	app := guiapp.New(true)
	f := &fakeAgent{events: make(chan agent.Event, 4)}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	b := gui.New(ctx, f, func(gui.Message) {})
	app.AttachSession(b, cancel)
	go b.Run()

	f.events <- agent.Event{Kind: agent.EvConfirm, Command: "x", Reply: make(chan agent.Decision, 1)}
	time.Sleep(100 * time.Millisecond)

	_, err := dispatch(app, "Confirm", json.RawMessage(`[99,"approve"]`))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestConcurrentDispatch(t *testing.T) {
	cli.Init("test")
	app := guiapp.New(true)
	in := strings.NewReader(
		`{"kind":"req","id":10,"method":"Info","params":[]}` + "\n" +
			`{"kind":"req","id":11,"method":"Monitor","params":[]}` + "\n" +
			`{"kind":"req","id":12,"method":"Busy","params":[]}` + "\n",
	)
	var out bytes.Buffer
	if err := (&Server{App: app, In: in, Out: &out}).Run(); err != nil {
		t.Fatal(err)
	}
	seen := map[int]bool{}
	for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		var env Envelope
		if err := json.Unmarshal([]byte(line), &env); err != nil {
			t.Fatalf("decode %q: %v", line, err)
		}
		if env.Kind != "res" || env.Error != "" {
			t.Fatalf("unexpected envelope: %+v", env)
		}
		seen[env.ID] = true
	}
	for _, id := range []int{10, 11, 12} {
		if !seen[id] {
			t.Fatalf("missing response id=%d in:\n%s", id, out.String())
		}
	}
}

func TestReviewDispatchRejectsInvalidRequests(t *testing.T) {
	for _, tc := range []struct {
		method, params string
		demo           bool
	}{
		{"CompareModels", `[["openai:test"],false]`, false},
		{"CompareModels", `[["openai:test","custom:test"],false]`, true},
		{"CompareModels", `[["openai:test","custom:test"]]`, false},
		{"ApplyReviewed", `["brew"]`, false},
	} {
		a := guiapp.New(tc.demo)
		if _, err := dispatch(a, tc.method, json.RawMessage(tc.params)); err == nil || a.Busy() {
			t.Fatal(tc)
		}
	}
}
