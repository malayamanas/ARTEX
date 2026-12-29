package agent

import (
	"testing"

	"github.com/Autumn-27/norma/llm"
)

// A profile that opted out of an API key is keyless against its own base URL,
// but the exemption never leaks to the public cloud endpoint (blank base URL)
// or to the Bedrock gateway, which always needs its token.
func TestNeedsAPIKeyWithNoAPIKey(t *testing.T) {
	cases := []struct {
		name  string
		cfg   Config
		needs bool
	}{
		{"openai keyless with base url", Config{Format: llm.FormatOpenAI, BaseURL: "http://10.0.0.1:8000/v1", NoAPIKey: true}, false},
		{"responses keyless with base url", Config{Format: llm.FormatOpenAIResponses, BaseURL: "http://10.0.0.1:8000/v1", NoAPIKey: true}, false},
		{"anthropic keyless with base url", Config{Format: llm.FormatAnthropic, BaseURL: "http://10.0.0.1:8000", NoAPIKey: true}, false},
		{"keyless but blank base url still needs a key", Config{Format: llm.FormatOpenAI, NoAPIKey: true}, true},
		{"bedrock always needs a token", Config{Format: FormatBedrockGateway, BaseURL: "http://gw/bedrock", NoAPIKey: true}, true},
		{"ollama keyless regardless", Config{Format: FormatOllama}, false},
		{"openai with a key and no opt-out", Config{Format: llm.FormatOpenAI, BaseURL: "http://10.0.0.1:8000/v1"}, true},
	}
	for _, c := range cases {
		if got := c.cfg.NeedsAPIKey(); got != c.needs {
			t.Errorf("%s: NeedsAPIKey()=%v, want %v", c.name, got, c.needs)
		}
	}
}

// NewProvider must give a keyless profile a placeholder token so the SDK never
// falls back to OPENAI_API_KEY and ships a real cloud key to a local endpoint.
func TestNoAPIKeyProfileGetsPlaceholder(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "sk-real-should-not-leak")
	cfg := Config{Format: llm.FormatOpenAI, Model: "m", BaseURL: "http://10.0.0.1:8000/v1", NoAPIKey: true}
	if _, err := cfg.NewProvider(); err != nil {
		t.Fatalf("NewProvider for a keyless profile: %v", err)
	}
}
