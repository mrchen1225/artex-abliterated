package agent

import (
	"testing"

	"github.com/Autumn-27/norma/llm"
)

// clearLLMEnv isolates a FromEnv case from the developer's shell and from the
// other cases in this file. t.Setenv restores every value when the test ends.
func clearLLMEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"ARTEX_LLM_PROVIDER", "ARTEX_LLM_MODEL", "ARTEX_LLM_BASE_URL",
		"ARTEX_LLM_API_KEY", "ARTEX_LLM_PROXY", "ARTEX_LLM_CUSTOM_HEADERS",
		"ARTEX_LLM_STREAM", "ANTHROPIC_API_KEY", "OPENAI_API_KEY",
		"ABLITERATED_API_KEY",
	} {
		t.Setenv(k, "")
	}
}

func TestAbliteratedEditionDefaults(t *testing.T) {
	clearLLMEnv(t)
	t.Setenv("ABLITERATED_API_KEY", "sk-abliterated-test")

	c, ok := FromEnv()
	if !ok {
		t.Fatal("ABLITERATED_API_KEY alone should configure the LLM")
	}
	if c.Format != llm.FormatOpenAI {
		t.Fatalf("format = %v, want OpenAI-compatible", c.Format)
	}
	if c.BaseURL != "https://api.abliteratedai.io/v1" {
		t.Fatalf("base URL = %q", c.BaseURL)
	}
	if c.Model != "deepseek-v4.1-flash-abliterated" {
		t.Fatalf("model = %q", c.Model)
	}
	if c.APIKey != "sk-abliterated-test" {
		t.Fatalf("API key was not read from ABLITERATED_API_KEY")
	}
	if !c.Stream {
		t.Fatal("streaming should stay enabled by default")
	}
}

func TestAbliteratedKeyWinsOverAmbientKeys(t *testing.T) {
	clearLLMEnv(t)
	t.Setenv("ABLITERATED_API_KEY", "sk-abl")
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-ambient")
	t.Setenv("OPENAI_API_KEY", "sk-oai-ambient")

	c, ok := FromEnv()
	if !ok || c.Format != llm.FormatOpenAI || c.APIKey != "sk-abl" {
		t.Fatalf("got ok=%v format=%v key=%q, want abliterated provider", ok, c.Format, c.APIKey)
	}
	if c.BaseURL != DefaultAbliteratedBaseURL || c.Model != DefaultAbliteratedModel {
		t.Fatalf("abliterated key leaked into another provider route: base=%q model=%q", c.BaseURL, c.Model)
	}
}

func TestExplicitProviderStillWins(t *testing.T) {
	clearLLMEnv(t)
	t.Setenv("ABLITERATED_API_KEY", "sk-abl")
	t.Setenv("ARTEX_LLM_PROVIDER", "openai")
	t.Setenv("OPENAI_API_KEY", "sk-oai")

	c, ok := FromEnv()
	if !ok || c.Format != llm.FormatOpenAI || c.APIKey != "sk-oai" || c.Model != "gpt-4o" {
		t.Fatalf("explicit openai provider was overridden: ok=%v format=%v key=%q model=%q", ok, c.Format, c.APIKey, c.Model)
	}
	if c.BaseURL != "" {
		t.Fatalf("explicit openai provider inherited our base URL %q", c.BaseURL)
	}
}

func TestAbliteratedEditionHonorsModelAndBaseOverrides(t *testing.T) {
	clearLLMEnv(t)
	t.Setenv("ABLITERATED_API_KEY", "sk-abl")
	t.Setenv("ARTEX_LLM_MODEL", "glm-5.4-abliterated")
	t.Setenv("ARTEX_LLM_BASE_URL", "https://gateway.example/v1")

	c, ok := FromEnv()
	if !ok || c.Model != "glm-5.4-abliterated" || c.BaseURL != "https://gateway.example/v1" || c.APIKey != "sk-abl" {
		t.Fatalf("overrides not honored: ok=%v model=%q base=%q", ok, c.Model, c.BaseURL)
	}
}

func TestExplicitAbliteratedProviderAcceptsGenericKey(t *testing.T) {
	clearLLMEnv(t)
	t.Setenv("ARTEX_LLM_PROVIDER", " Abliterated ")
	t.Setenv("ARTEX_LLM_API_KEY", "sk-generic-env")

	c, ok := FromEnv()
	if !ok || c.Format != llm.FormatOpenAI || c.APIKey != "sk-generic-env" {
		t.Fatalf("explicit abliterated provider: ok=%v format=%v key=%q", ok, c.Format, c.APIKey)
	}
	if c.BaseURL != DefaultAbliteratedBaseURL || c.Model != DefaultAbliteratedModel {
		t.Fatalf("defaults missing: base=%q model=%q", c.BaseURL, c.Model)
	}
}

func TestNoKeysStillMeansUIOnly(t *testing.T) {
	clearLLMEnv(t)
	if _, ok := FromEnv(); ok {
		t.Fatal("without any credential FromEnv should stay unconfigured")
	}
}
