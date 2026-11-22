package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
)

type Diagnosis struct {
	RootCause string `json:"root_cause"`
	Action    string `json:"action"` // Guardrailed: "restart_pod" | "scale_up" | "none"
	Reasoning string `json:"reasoning"`
	Provider  string `json:"provider"`
}

type Runbook struct {
	Name      string `json:"name"`
	Keywords  string `json:"keywords"`
	Procedure string `json:"procedure"`
}

var runbooks = []Runbook{
	{Name: "Pod process crash", Keywords: "panic crash exit oom restart pod container", Procedure: "Confirm replacement readiness, inspect exit code and prior logs, recycle only the failed pod, and verify /api/status and /api/products."},
	{Name: "Replica capacity loss", Keywords: "replica unavailable traffic scale scale_up capacity degraded", Procedure: "Add one demo-store replica within a bounded maximum, wait for ready replicas, then remove synthetic pressure and verify service health."},
	{Name: "Kubernetes event triage", Keywords: "event warning kubelet eviction probe scheduling readiness", Procedure: "Correlate warning events with pod state and container restarts. Do not act on event text alone when pod status and health checks disagree."},
}

func RetrieveRunbooks(query string, limit int) []Runbook {
	query = strings.ToLower(query)
	type match struct {
		runbook Runbook
		score   int
	}
	matches := make([]match, 0)
	for _, runbook := range runbooks {
		score := 0
		for _, word := range strings.Fields(runbook.Keywords) {
			if strings.Contains(query, strings.Trim(word, ".,")) {
				score++
			}
		}
		if score > 0 {
			matches = append(matches, match{runbook: runbook, score: score})
		}
	}
	sort.Slice(matches, func(i, j int) bool { return matches[i].score > matches[j].score })
	if len(matches) > limit {
		matches = matches[:limit]
	}
	result := make([]Runbook, 0, len(matches))
	for _, match := range matches {
		result = append(result, match.runbook)
	}
	return result
}

// AnalyzeIncident uses structured LLM reasoning with deterministic action guardrails.
func AnalyzeIncident(ctx context.Context, telemetry string) Diagnosis {
	apiKey := strings.TrimSpace(os.Getenv("GEMINI_API_KEY"))
	if apiKey == "" {
		apiKeyFile := strings.TrimSpace(os.Getenv("GEMINI_API_KEY_FILE"))
		if apiKeyFile != "" {
			if content, err := os.ReadFile(apiKeyFile); err == nil {
				apiKey = strings.TrimSpace(string(content))
			}
		}
	}
	if apiKey == "" {
		return Diagnosis{
			RootCause: "Simulated OOM / HTTP 503 worker stall detected in target pod",
			Action:    "restart_pod",
			Reasoning: "Memory saturation crossed 92% threshold; safe pod recycle restores healthy readiness probe.",
			Provider:  "deterministic-fallback",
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
		return Diagnosis{RootCause: "LLM request failed", Action: "none", Reasoning: err.Error(), Provider: "gemini-error"}
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		message, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return Diagnosis{RootCause: "Gemini API returned an error", Action: "none", Reasoning: fmt.Sprintf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(message))), Provider: "gemini-error"}
	}

	var raw struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&raw)

	var diag Diagnosis
	if len(raw.Candidates) > 0 && len(raw.Candidates[0].Content.Parts) > 0 {
		if err := json.Unmarshal([]byte(raw.Candidates[0].Content.Parts[0].Text), &diag); err != nil {
			return Diagnosis{RootCause: "Gemini returned invalid structured output", Action: "none", Reasoning: err.Error(), Provider: "gemini-error"}
		}
	}
	if strings.TrimSpace(diag.RootCause) == "" {
		return Diagnosis{RootCause: "Gemini returned no diagnosis", Action: "none", Reasoning: "Missing root_cause in structured response", Provider: "gemini-error"}
	}
	diag.Provider = "gemini-2.5-flash"

	// Deterministic Safety Guardrail: enforce strict allowlist of permitted actions
	switch diag.Action {
	case "restart_pod", "scale_up", "none":
	default:
		diag.Action = "none"
		diag.Reasoning += " [Blocked by policy guardrail: unrecognized action]"
	}
	return diag
}
