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
	What      string `json:"what_happened"`
	Broke     string `json:"what_broke"`
	Fix       string `json:"fix_taken"`
	Thinking  string `json:"ai_thinking,omitempty"`
	Response  string `json:"ai_response,omitempty"`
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

func fallbackDiagnosis(telemetry string) Diagnosis {
	severity := "Outage"
	scenario := "NovaStore outage"
	if before, _, ok := strings.Cut(telemetry, " incident:"); ok {
		severity = strings.TrimSpace(before)
	}
	if _, after, ok := strings.Cut(telemetry, " incident: "); ok {
		if details, _, ok := strings.Cut(after, "; "); ok {
			scenario = strings.TrimSpace(details)
		}
	}

	rootCause := "The NovaStore checkout worker stopped unexpectedly."
	what := "The " + strings.ToLower(severity) + " outage test, \"" + scenario + "\", affected a NovaStore shop copy during active checkout traffic."
	broke := "The affected shop copy stopped responding, so customers could receive an unavailable page or an HTTP 503 error."
	reasoning := "A fresh container gives the checkout service a clean process and restores readiness."

	switch strings.ToLower(scenario) {
	case "slow checkout response":
		rootCause = "A NovaStore checkout process became slow enough to disrupt live requests."
		broke = "Checkout requests became slow and could time out while the affected shop copy remained in service."
		reasoning = "Restarting the affected copy clears stalled process state and restores normal checkout latency."
	case "checkout process panic":
		rootCause = "A NovaStore checkout process panicked and exited unexpectedly."
		broke = "The affected checkout process stopped, causing checkout requests to lose one shop copy."
		reasoning = "Replacing the panicked process with a fresh container is the bounded recovery."
	case "novastore replica failure":
		rootCause = "One or more NovaStore replicas stopped serving checkout traffic."
		broke = "Replica capacity dropped, so remaining NovaStore copies handled a larger share of checkout traffic."
		reasoning = "A fresh replica restores capacity and Kubernetes readiness before traffic is restored."
	case "region-level service degradation":
		rootCause = "Multiple NovaStore replicas became unavailable at the same time."
		broke = "Both shop copies were unavailable, leaving the storefront unable to serve checkout traffic."
		reasoning = "Replacing the unavailable copies restores two ready replicas and service capacity."
	case "complete novastore outage":
		rootCause = "No healthy NovaStore copy remained available for checkout traffic."
		broke = "The complete shop service was unavailable, so customers could not reach checkout."
		reasoning = "Recycling the failed copies must restore at least two ready NovaStore replicas."
	}

	fix := "OpsPilot restarted the affected " + severity + " NovaStore copy and Kubernetes replaced it with a fresh healthy copy."
	response, _ := json.Marshal(map[string]string{
		"root_cause": rootCause,
		"action":     "restart_pod",
		"reasoning":  reasoning,
	})
	return Diagnosis{
		RootCause: rootCause,
		Action:    "restart_pod",
		Reasoning: reasoning,
		Provider:  "deterministic-fallback",
		What:      what,
		Broke:     broke,
		Fix:       fix,
		Thinking:  reasoning,
		Response:  string(response),
	}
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
		for _, envPath := range []string{"internal/ai/.env", ".env"} {
			if content, err := os.ReadFile(envPath); err == nil {
				for _, line := range strings.Split(string(content), "\n") {
					line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "export "))
					key, value, ok := strings.Cut(line, "=")
					if ok && (strings.TrimSpace(key) == "GEMINI_API_KEY" || strings.TrimSpace(key) == "gemini_key") {
						apiKey = strings.Trim(strings.TrimSpace(value), `"'`)
						break
					}
				}
			}
			if apiKey != "" {
				break
			}
		}
	}
	if apiKey == "" {
		return fallbackDiagnosis(telemetry)
	}

	prompt := fmt.Sprintf(`You are an autonomous SRE agent writing for a non-technical operations audience. Analyze this Kubernetes telemetry and respond ONLY with valid JSON matching {"root_cause":"...","what_happened":"...","what_broke":"...","fix_taken":"...","action":"restart_pod|scale_up|none","reasoning":"..."}. Explain what happened, which customer-facing service broke, and what the system should do to fix it. Do not use unexplained acronyms. Do not claim a fix was completed unless the telemetry says recovery occurred. Telemetry: %s`, telemetry)

	body, _ := json.Marshal(map[string]any{
		"contents": []map[string]any{
			{"parts": []map[string]string{{"text": prompt}}},
		},
		"generationConfig": map[string]any{
			"responseMimeType": "application/json",
			"thinkingConfig": map[string]any{
				"includeThoughts": true,
			},
		},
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
					Text    string `json:"text"`
					Thought bool   `json:"thought"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&raw)

	var diag Diagnosis
	if len(raw.Candidates) > 0 && len(raw.Candidates[0].Content.Parts) > 0 {
		var thinkingParts []string
		var responseParts []string
		for _, part := range raw.Candidates[0].Content.Parts {
			if strings.TrimSpace(part.Text) == "" {
				continue
			}
			if part.Thought {
				thinkingParts = append(thinkingParts, strings.TrimSpace(part.Text))
			} else {
				responseParts = append(responseParts, strings.TrimSpace(part.Text))
			}
		}
		diag.Thinking = strings.TrimSpace(strings.Join(thinkingParts, "\n\n"))
		diag.Response = strings.TrimSpace(strings.Join(responseParts, "\n\n"))
		if err := json.Unmarshal([]byte(diag.Response), &diag); err != nil {
			return Diagnosis{
				RootCause: "Gemini returned invalid structured output",
				Action:    "none",
				Reasoning: err.Error(),
				Provider:  "gemini-error",
				Thinking:  diag.Thinking,
				Response:  diag.Response,
			}
		}
	}
	if strings.TrimSpace(diag.RootCause) == "" {
		return Diagnosis{RootCause: "Gemini returned no diagnosis", Action: "none", Reasoning: "Missing root_cause in structured response", Provider: "gemini-error"}
	}
	diag.Provider = "gemini-2.5-flash"

	if strings.TrimSpace(diag.What) == "" {
		diag.What = "The NovaStore checkout worker stopped during the active outage test."
	}
	if strings.TrimSpace(diag.Broke) == "" {
		diag.Broke = "The affected shop copy stopped responding, so customers could not complete checkout until the copy was replaced."
	}
	if strings.TrimSpace(diag.Fix) == "" {
		diag.Fix = "OpsPilot is preparing a guarded Kubernetes recovery action."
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
