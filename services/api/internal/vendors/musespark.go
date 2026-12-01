package vendors

import (
	"os"
	"strings"
)

// MuseSpark defaults from CV/AIprovider.md (secret never hardcoded).
// BaseURL default https://api.meta.ai/v1, model default "Muse Spark 1.2 Contributor".
// API key must come from env AI_API_KEY (loaded via scripts/ai_env.sh from CV/AIprovider.md).
func MuseSparkBaseURL(provBase string) string {
	if strings.TrimSpace(provBase) != "" {
		return strings.TrimRight(provBase, "/")
	}
	if v := strings.TrimSpace(os.Getenv("AI_BASE_URL")); v != "" {
		return strings.TrimRight(v, "/")
	}
	return "https://api.meta.ai/v1"
}

func MuseSparkModel(m string) string {
	if strings.TrimSpace(m) != "" {
		return m
	}
	if v := strings.TrimSpace(os.Getenv("AI_MODEL")); v != "" {
		return v
	}
	return "Muse Spark 1.2 Contributor"
}

func MuseSparkKey(provID string, explicit string) string {
	if strings.TrimSpace(explicit) != "" {
		return explicit
	}
	// provider-specific override first
	up := ""
	for _, r := range provID {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			up += string(r)
		} else {
			up += "_"
		}
	}
	if v := strings.TrimSpace(os.Getenv("NEXUS_KEY_" + strings.ToUpper(up))); v != "" {
		return v
	}
	return strings.TrimSpace(os.Getenv("AI_API_KEY"))
}

// IsMuseSpark reports whether a provider/model routes to Muse Spark.
func IsMuseSpark(provType, modelName string) bool {
	if provType == "muse-spark" || provType == "musespark" {
		return true
	}
	m := strings.ToLower(modelName)
	return strings.Contains(m, "muse spark")
}
