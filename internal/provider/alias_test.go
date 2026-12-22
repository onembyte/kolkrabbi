package provider_test

import (
	"testing"

	"github.com/onembyte/kolkrabbi/internal/provider"
)

func TestResolveModelAlias(t *testing.T) {
	t.Parallel()
	tests := []struct {
		input string
		want  string
	}{
		{"sonnet", "~anthropic/claude-sonnet-latest"},
		{"claude", "~anthropic/claude-sonnet-latest"},
		{"haiku", "~anthropic/claude-haiku-latest"},
		{"opus", "~anthropic/claude-opus-latest"},
		{"gpt", "openai/gpt-4o"},
		{"gpt-4o", "openai/gpt-4o"},
		{"mini", "openai/gpt-4o-mini"},
		{"gpt-4o-mini", "openai/gpt-4o-mini"},
		{"flash", "~google/gemini-flash-latest"},
		{"gemini", "~google/gemini-flash-latest"},
		{"pro", "~google/gemini-pro-latest"},
		{"deepseek", "~deepseek/deepseek-pro-latest"},
		{"r1", "deepseek/deepseek-r1-0528"},
		{"coder", "qwen/qwen3-coder"},
		{"free", "openrouter/free"},
		{"auto", "openrouter/auto"},
		{"claude-pro", "claude-sonnet"},
		{"claude-max", "claude-opus"},
		{"gpt-plus", "ChatGPT Plus/gpt-5.6-sol"},
		{"gpt-pro", "ChatGPT Pro/gpt-5.6-pro"},
		// Passthrough for full vendor IDs or unrecognized names
		{"meta-llama/llama-3.3-70b-instruct", "meta-llama/llama-3.3-70b-instruct"},
		{"custom/model-id", "custom/model-id"},
		// OpenAI's o3 is gone from the gateway. A shortcut that quietly meant
		// another model would be a swap nobody asked for.
		{"o3", "o3"},
		{"o3-mini", "o3-mini"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := provider.ResolveModelAlias(tt.input)
			if got != tt.want {
				t.Errorf("ResolveModelAlias(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestSubscriptionModelShortcutForKeepsSharedModelsPlanQualified(t *testing.T) {
	t.Parallel()
	tests := []struct {
		plan, model, want string
	}{
		{"ChatGPT Plus", "gpt-5.6-sol", "gpt-plus"},
		{"ChatGPT Plus", "gpt-5.6-terra", "gpt-plus-terra"},
		{"ChatGPT Plus", "gpt-5.6-luna", "gpt-plus-luna"},
		{"ChatGPT Pro", "gpt-5.6-pro", "gpt-pro"},
		{"ChatGPT Pro", "gpt-5.6-sol", "gpt-pro-sol"},
		{"ChatGPT Pro", "gpt-5.6-terra", "gpt-pro-terra"},
		{"ChatGPT Pro", "gpt-5.6-luna", "gpt-pro-luna"},
	}
	for _, test := range tests {
		if got := provider.SubscriptionModelShortcutFor(test.plan, test.model); got != test.want {
			t.Errorf("SubscriptionModelShortcutFor(%q, %q) = %q, want %q", test.plan, test.model, got, test.want)
		}
	}
}
