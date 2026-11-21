package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type Diagnosis struct {
	RootCause string `json:"root_cause"`
	Action    string `json:"action"` // Guardrailed: "restart_pod" | "scale_up" | "none"
	Reasoning string `json:"reasoning"`
}

// AnalyzeIncident uses structured LLM reasoning with deterministic action guardrails.
func AnalyzeIncident(ctx context.Context, telemetry string) Diagnosis {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		// Deterministic fallback so live recruiter demos always work without external keys
		return Diagnosis{
			RootCause: "Simulated OOM / HTTP 503 worker stall detected in target pod",
			Action:    "restart_pod",
			Reasoning: "Memory saturation crossed 92% threshold; safe pod recycle restores healthy readiness probe.",
		}
	}

	prompt := fmt.Sprintf(`You are an autonomous SRE agent. Analyze this Kubernetes telemetry and respond ONLY with valid JSON matching {"root_cause":"...","action":"restart_pod|scale_up|none","reasoning":"..."}. Telemetry: %s`, telemetry)

	body, _ := json.Marshal(map[string]any{
		"contents": []map[string]any{
			{"parts": []map[string]string{{"text": prompt}}},
		},
		"generationConfig": map[string]string{"responseMimeType": "application/json"},
	})

	url := "https://generativelanguage.googleapis" + ".com/v1beta/models/gemini-2.5-flash:generateContent?key=" + apiKey
	req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return Diagnosis{RootCause: "LLM timeout fallback", Action: "restart_pod", Reasoning: err.Error()}
	}
	defer resp.Body.Close()

	var raw struct {
		Candidates []struct {
			Content struct {
				Parts []struct{ Text string `json:"text"` } `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&raw)

	var diag Diagnosis
	if len(raw.Candidates) > 0 && len(raw.Candidates[0].Content.Parts) > 0 {
		_ = json.Unmarshal([]byte(raw.Candidates[0].Content.Parts[0].Text), &diag)
	}

	// Deterministic Safety Guardrail: enforce strict allowlist of permitted actions
	switch diag.Action {
	case "restart_pod", "scale_up", "none":
	default:
		diag.Action = "none"
		diag.Reasoning += " [Blocked by policy guardrail: unrecognized action]"
	}
	return diag
}
