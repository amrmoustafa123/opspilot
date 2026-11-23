package ai

import (
	"bufio"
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
const DefaultGeminiModel = "gemini-3.5-flash"

func CurrentGeminiModel() string {
	if m := strings.TrimSpace(os.Getenv("GEMINI_MODEL")); m != "" {
		return m
	}
	return DefaultGeminiModel
}

const GeminiModel = DefaultGeminiModel
var geminiModel = DefaultGeminiModel

func formatErrorMessage(statusCode int, body []byte) string {
	var parsed struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &parsed); err == nil && parsed.Error.Message != "" {
		return parsed.Error.Message
	}
	msg := strings.TrimSpace(string(body))
	if len(msg) > 200 {
		msg = msg[:197] + "..."
	}
	return msg
}

func redactGeminiError(err error) error {
	if err == nil {
		return nil
	}
	message := err.Error()
	if apiKey := geminiAPIKey(); apiKey != "" {
		message = strings.ReplaceAll(message, apiKey, "[REDACTED]")
	}
	return fmt.Errorf("Gemini request failed: %s", strings.Split(message, "?key=")[0])
}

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

type OutagePlan struct {
	Severity string `json:"severity"`
	Scenario string `json:"scenario"`
	Target   string `json:"target"`
	Reason   string `json:"reason"`
	Provider string `json:"provider"`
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

func geminiAPIKey() string {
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
	return apiKey
}

func GenerateOutage(ctx context.Context) (OutagePlan, error) {
	apiKey := geminiAPIKey()
	if apiKey == "" {
		return OutagePlan{}, fmt.Errorf("Gemini API key is not configured")
	}
	stack := "The demo system is NovaStore: a Kubernetes deployment with 1-2 demo-store pods, a reverse proxy, frontend API, cart, payment, Redis, and PostgreSQL. Only NovaStore demo-store pod restarts are currently executable."
	prompt := fmt.Sprintf(`You are generating a safe outage scenario for a live Kubernetes demo. Use only this stack: %s
Choose exactly one permitted scenario: Minor/Slow checkout response, Moderate/Checkout process panic, Major/NovaStore replica failure, Critical/Region-level service degradation, or Catastrophic/Complete NovaStore outage.
Respond ONLY with valid JSON matching {"severity":"Minor|Moderate|Major|Critical|Catastrophic","scenario":"exact permitted scenario name","target":"demo-store","reason":"one concrete sentence based only on the permitted scenario"}.
Do not invent components, credentials, external dependencies, or destructive actions outside the permitted stack.`, stack)
	body, _ := json.Marshal(map[string]any{
		"contents":         []map[string]any{{"parts": []map[string]string{{"text": prompt}}}},
		"generationConfig": map[string]any{"responseMimeType": "application/json"},
	})
	model := CurrentGeminiModel()
	url := "https://generativelanguage.googleapis" + ".com/v1beta/models/" + model + ":generateContent?key=" + apiKey
	req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return OutagePlan{}, redactGeminiError(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		rawBody, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return OutagePlan{}, fmt.Errorf("Gemini outage generation returned HTTP %d: %s", resp.StatusCode, formatErrorMessage(resp.StatusCode, rawBody))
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
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return OutagePlan{}, err
	}
	if len(raw.Candidates) == 0 || len(raw.Candidates[0].Content.Parts) == 0 {
		return OutagePlan{}, fmt.Errorf("Gemini outage generation returned no candidates")
	}
	text := strings.TrimSpace(raw.Candidates[0].Content.Parts[0].Text)
	text = strings.TrimSpace(strings.TrimPrefix(text, "```json"))
	text = strings.TrimSpace(strings.TrimSuffix(text, "```"))
	var plan OutagePlan
	if err := json.Unmarshal([]byte(text), &plan); err != nil {
		return OutagePlan{}, fmt.Errorf("Gemini outage generation returned invalid JSON")
	}
	severity := strings.TrimSpace(plan.Severity)
	severityLower := strings.ToLower(severity)
	switch {
	case strings.Contains(severityLower, "catastrophic"):
		severity = "Catastrophic"
	case strings.Contains(severityLower, "critical"):
		severity = "Critical"
	case strings.Contains(severityLower, "major"):
		severity = "Major"
	case strings.Contains(severityLower, "moderate"):
		severity = "Moderate"
	case strings.Contains(severityLower, "minor"):
		severity = "Minor"
	}
	plan.Severity = severity
	scenarioLower := strings.ToLower(strings.TrimSpace(plan.Scenario))
	switch {
	case strings.Contains(scenarioLower, "complete novastore outage"), strings.Contains(scenarioLower, "complete nova store outage"):
		plan.Scenario = "Complete NovaStore outage"
	case strings.Contains(scenarioLower, "region-level"), strings.Contains(scenarioLower, "region level"), strings.Contains(scenarioLower, "service degradation"):
		plan.Scenario = "Region-level service degradation"
	case strings.Contains(scenarioLower, "replica failure"), strings.Contains(scenarioLower, "replica"):
		plan.Scenario = "NovaStore replica failure"
	case strings.Contains(scenarioLower, "panic"), strings.Contains(scenarioLower, "checkout process"):
		plan.Scenario = "Checkout process panic"
	case strings.Contains(scenarioLower, "slow checkout"), strings.Contains(scenarioLower, "slow response"):
		plan.Scenario = "Slow checkout response"
	}
	targetLower := strings.ToLower(strings.TrimSpace(plan.Target))
	if targetLower == "demo-store" || targetLower == "demo store" || targetLower == "novastore" || targetLower == "nova-store" {
		plan.Target = "demo-store"
	}
	allowed := map[string]bool{
		"Slow checkout response":           true,
		"Checkout process panic":           true,
		"NovaStore replica failure":        true,
		"Region-level service degradation": true,
		"Complete NovaStore outage":        true,
	}
	if !allowed[plan.Scenario] || plan.Target != "demo-store" {
		return OutagePlan{}, fmt.Errorf("Gemini outage plan used an unsupported scenario or target")
	}
	severityAllowed := map[string]bool{"Minor": true, "Moderate": true, "Major": true, "Critical": true, "Catastrophic": true}
	if !severityAllowed[plan.Severity] {
		return OutagePlan{}, fmt.Errorf("Gemini outage plan used an unsupported severity")
	}
	plan.Provider = model
	return plan, nil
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
func AnalyzeIncident(ctx context.Context, telemetry string, onThinking ...func(string)) Diagnosis {
	apiKey := geminiAPIKey()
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

	model := CurrentGeminiModel()
	url := "https://generativelanguage.googleapis" + ".com/v1beta/models/" + model + ":streamGenerateContent?alt=sse&key=" + apiKey
	req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		safeErr := redactGeminiError(err)
		return Diagnosis{RootCause: "LLM request failed", Action: "none", Reasoning: safeErr.Error(), Provider: "gemini-error"}
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		rawBody, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return Diagnosis{RootCause: "Gemini API returned an error", Action: "none", Reasoning: fmt.Sprintf("HTTP %d: %s", resp.StatusCode, formatErrorMessage(resp.StatusCode, rawBody)), Provider: "gemini-error"}
	}

	type streamChunk struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text    string `json:"text"`
					Thought bool   `json:"thought"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	var thinkingParts []string
	var responseParts []string
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if payload == "" || payload == "[DONE]" {
			continue
		}
		var chunk streamChunk
		if err := json.Unmarshal([]byte(payload), &chunk); err != nil {
			continue
		}
		if len(chunk.Candidates) == 0 {
			continue
		}
		for _, part := range chunk.Candidates[0].Content.Parts {
			text := strings.TrimSpace(part.Text)
			if text == "" {
				continue
			}
			if part.Thought {
				thinkingParts = append(thinkingParts, text)
				if len(onThinking) > 0 && onThinking[0] != nil {
					onThinking[0](strings.TrimSpace(strings.Join(thinkingParts, "")))
				}
			} else {
				responseParts = append(responseParts, text)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return Diagnosis{RootCause: "Gemini thinking stream failed", Action: "none", Reasoning: err.Error(), Provider: "gemini-error"}
	}

	var diag Diagnosis
	diag.Thinking = strings.TrimSpace(strings.Join(thinkingParts, ""))
	diag.Response = strings.TrimSpace(strings.Join(responseParts, ""))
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
	if strings.TrimSpace(diag.RootCause) == "" {
		return Diagnosis{RootCause: "Gemini returned no diagnosis", Action: "none", Reasoning: "Missing root_cause in structured response", Provider: "gemini-error"}
	}
	diag.Provider = model

	if strings.TrimSpace(diag.What) == "" {
		contextDiag := fallbackDiagnosis(telemetry)
		diag.What = contextDiag.What
	}
	if strings.TrimSpace(diag.Broke) == "" {
		contextDiag := fallbackDiagnosis(telemetry)
		diag.Broke = contextDiag.Broke
	}
	if strings.TrimSpace(diag.Fix) == "" {
		contextDiag := fallbackDiagnosis(telemetry)
		diag.Fix = contextDiag.Fix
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
