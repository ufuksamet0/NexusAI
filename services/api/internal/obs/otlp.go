package obs

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"time"
)

// Best-effort OTLP/HTTP export. If OTLP_HTTP_ENDPOINT is unset, this is a
// no-op (documented queued path). Failures never affect requests: short
// timeout, fire-and-forget, no retries, no error propagation.
func MaybeExport(traceID, path string, latencyMs int64, status int) {
	endpoint := os.Getenv("OTLP_HTTP_ENDPOINT")
	if endpoint == "" {
		return
	}
	go func() {
		body, _ := json.Marshal(map[string]any{
			"traceId": traceID, "path": path,
			"latencyMs": latencyMs, "status": status,
			"service": "nexusai-gateway",
		})
		req, err := http.NewRequest("POST", endpoint, bytes.NewReader(body))
		if err != nil {
			return
		}
		req.Header.Set("Content-Type", "application/json")
		c := &http.Client{Timeout: 500 * time.Millisecond}
		resp, err := c.Do(req)
		if err != nil {
			return
		}
		resp.Body.Close()
	}()
}
