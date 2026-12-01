package vendors

import (
	"os"
	"testing"
)

func TestMuseSparkDefaults(t *testing.T) {
	os.Unsetenv("AI_BASE_URL")
	os.Unsetenv("AI_MODEL")
	if got := MuseSparkBaseURL(""); got != "https://api.meta.ai/v1" {
		t.Fatalf("base default = %q", got)
	}
	if got := MuseSparkModel(""); got != "Muse Spark 1.2 Contributor" {
		t.Fatalf("model default = %q", got)
	}
	if !IsMuseSpark("muse-spark", "anything") {
		t.Fatal("type detection failed")
	}
	if !IsMuseSpark("openai-compatible", "Muse Spark 1.2 Contributor") {
		t.Fatal("model-name detection failed")
	}
	if IsMuseSpark("local-demo", "demo-echo-1") {
		t.Fatal("false positive on local-demo")
	}
}

func TestMuseSparkKeyNeverHardcoded(t *testing.T) {
	os.Unsetenv("AI_API_KEY")
	os.Unsetenv("NEXUS_KEY_PROV1")
	if k := MuseSparkKey("prov1", ""); k != "" {
		t.Fatalf("expected empty without env, got len %d", len(k))
	}
	t.Setenv("AI_API_KEY", "test-key-123")
	if k := MuseSparkKey("prov1", ""); k != "test-key-123" {
		t.Fatalf("env key not honored")
	}
}
