package llm

import "testing"

func TestUsesAnthropicEndpoint(t *testing.T) {
	cases := map[string]bool{
		"claude-sonnet-4": true,
		"Claude-Opus-4":   true,
		"qwen3-plus":      true,
		"qwen3-flash":     true,
		"qwen2.5-coder":   false,
		"gpt-4.1":         false,
		"gemini-2.5-pro":  false,
	}
	for model, want := range cases {
		if got := usesAnthropicEndpoint(model); got != want {
			t.Errorf("usesAnthropicEndpoint(%q)=%v want %v", model, got, want)
		}
	}
}

func TestOpenCodeSwitchModelSameEndpoint(t *testing.T) {
	oc := newOpenCode(Options{APIKey: "test", BaseURL: "http://127.0.0.1:9"})
	chat := oc.NewChat("claude-sonnet-4", "sys", nil).(*openCodeChat)
	if !chat.anthropic {
		t.Fatal("claude should use anthropic endpoint")
	}
	if err := chat.SwitchModel("claude-opus-4"); err != nil {
		t.Fatal(err)
	}
	if err := chat.SwitchModel("gpt-4.1"); err == nil {
		t.Fatal("switching to openai-endpoint model must fail")
	}
}

func TestOpenCodeNewChatRoutes(t *testing.T) {
	oc := newOpenCode(Options{APIKey: "test"})
	a := oc.NewChat("claude-haiku-4", "s", nil).(*openCodeChat)
	o := oc.NewChat("gpt-4.1-mini", "s", nil).(*openCodeChat)
	if !a.anthropic || o.anthropic {
		t.Fatalf("routing: claude anthropic=%v gpt anthropic=%v", a.anthropic, o.anthropic)
	}
}
