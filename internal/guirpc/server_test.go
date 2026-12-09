package guirpc

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/lcajigasm/omega/internal/cli"
	"github.com/lcajigasm/omega/internal/guiapp"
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
