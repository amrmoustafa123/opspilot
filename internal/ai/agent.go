package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var DefaultGeminiModels = []string{
	"gemini-3.5-flash",
	"gemini-3.5-flash-lite",
	"gemini-3.6-flash",
	"gemini-3-flash-preview",
	"gemini-flash-lite-latest",
	"gemini-3.1-flash-lite-preview",
}

const (
	DefaultGeminiModel         = "gemini-3.5-flash"
	GeminiModel                = DefaultGeminiModel
	DefaultRateLimitCooldown   = 10 * time.Minute
	DefaultUnavailableCooldown = 30 * time.Second
)

var geminiModel = DefaultGeminiModel

var (
	modelMu           sync.RWMutex
	unavailableModels = make(map[string]time.Time)
	aiDisabledUntil   time.Time
	aiDisabledReason  = "AI features temporarily unavailable: all Gemini models are rate limited or temporarily unavailable"
	activeModelIndex  int
)

func GetModelsPool() []string {
	if custom := strings.TrimSpace(os.Getenv("GEMINI_MODELS")); custom != "" {
		parts := strings.Split(custom, ",")
		var pool []string
		for _, p := range parts {
			if s := strings.TrimSpace(p); s != "" {
				pool = append(pool, s)
			}
		}
		if len(pool) > 0 {
			return pool
		}
	}
	pool := append([]string(nil), DefaultGeminiModels...)
	if single := strings.TrimSpace(os.Getenv("GEMINI_MODEL")); single != "" {
		found := -1
		for i, m := range pool {
			if m == single {
				found = i
				break
			}
		}
		if found > 0 {
			pool = append([]string{single}, append(pool[:found], pool[found+1:]...)...)
		} else if found == -1 {
			pool = append([]string{single}, pool...)
		}
	}
	return pool
}

func CurrentGeminiModel() string {
	modelMu.Lock()
	defer modelMu.Unlock()
	pool := GetModelsPool()
	now := time.Now()

	if activeModelIndex >= 0 && activeModelIndex < len(pool) {
		current := pool[activeModelIndex]
		if until, ok := unavailableModels[current]; !ok || now.After(until) {
			return current
		}
	}

	for i, m := range pool {
		if until, ok := unavailableModels[m]; !ok || now.After(until) {
			activeModelIndex = i
			return m
		}
	}

	if len(pool) > 0 {
		return pool[0]
	}
	return DefaultGeminiModel
}

func SetCurrentGeminiModel(m string) {
	modelMu.Lock()
	defer modelMu.Unlock()
	pool := GetModelsPool()
	for i, name := range pool {
		if name == m {
			activeModelIndex = i
			return
		}
	}
}

func IsAIDisabled() (bool, string) {
	modelMu.Lock()
	defer modelMu.Unlock()
	now := time.Now()
	if now.Before(aiDisabledUntil) {
		return true, aiDisabledReason
	}
	pool := GetModelsPool()
	allExhausted := true
	var earliestExpiry time.Time
	for _, m := range pool {
		until, ok := unavailableModels[m]
		if !ok || now.After(until) {
			allExhausted = false
			break
		}
		if earliestExpiry.IsZero() || until.Before(earliestExpiry) {
			earliestExpiry = until
		}
	}
	if allExhausted && len(pool) > 0 {
		if earliestExpiry.IsZero() || earliestExpiry.Before(now) {
			earliestExpiry = now.Add(DefaultRateLimitCooldown)
		}
		aiDisabledUntil = earliestExpiry
		return true, aiDisabledReason
	}
	return false, ""
}

func MarkModelUnavailable(model string, cooldown ...time.Duration) (string, error) {
	modelMu.Lock()
	defer modelMu.Unlock()

	cd := DefaultRateLimitCooldown
	if len(cooldown) > 0 && cooldown[0] > 0 {
		cd = cooldown[0]
	}
	now := time.Now()
	unavailableModels[model] = now.Add(cd)

	pool := GetModelsPool()
	nextIdx := -1
	for offset := 1; offset <= len(pool); offset++ {
		candidateIdx := (activeModelIndex + offset) % len(pool)
		cand := pool[candidateIdx]
		if until, ok := unavailableModels[cand]; !ok || now.After(until) {
			nextIdx = candidateIdx
			break
		}
	}

	if nextIdx != -1 {
		activeModelIndex = nextIdx
		nextModel := pool[activeModelIndex]
		return nextModel, nil
	}

	aiDisabledUntil = time.Time{}
	for _, name := range pool {
		if until, ok := unavailableModels[name]; ok &&
			(aiDisabledUntil.IsZero() || until.Before(aiDisabledUntil)) {
			aiDisabledUntil = until
		}
	}
	return "", errors.New(aiDisabledReason)
}

func MarkModelRateLimited(model string, cooldown ...time.Duration) (string, error) {
	return MarkModelUnavailable(model, cooldown...)
}

func ResetRateLimits() {
	modelMu.Lock()
	defer modelMu.Unlock()
	unavailableModels = make(map[string]time.Time)
	aiDisabledUntil = time.Time{}
	activeModelIndex = 0
}

func isRetryableGeminiError(statusCode int, body []byte, err error) bool {
	if statusCode == http.StatusTooManyRequests || statusCode == http.StatusServiceUnavailable {
		return true
	}
	text := ""
	if len(body) > 0 {
		text += " " + strings.ToLower(string(body))
	}
	if err != nil {
		text += " " + strings.ToLower(err.Error())
	}
	return strings.Contains(text, "resource_exhausted") ||
		strings.Contains(text, "quota exceeded") ||
		strings.Contains(text, "exceeded your current quota") ||
		strings.Contains(text, "rate limit") ||
		strings.Contains(text, "rate-limit") ||
		strings.Contains(text, "ratelimit") ||
		strings.Contains(text, "http 429") ||
		strings.Contains(text, "status 429") ||
		strings.Contains(text, "http 503") ||
		strings.Contains(text, "status 503") ||
		strings.Contains(text, "service unavailable")
}

func geminiRetryCooldown(statusCode int, retryAfter string) time.Duration {
	fallback := DefaultUnavailableCooldown
	if statusCode == http.StatusTooManyRequests {
		fallback = DefaultRateLimitCooldown
	}

	retryAfter = strings.TrimSpace(retryAfter)
	if seconds, err := strconv.ParseInt(retryAfter, 10, 64); err == nil && seconds > 0 &&
		seconds <= int64((time.Duration(1<<63-1))/time.Second) {
		return time.Duration(seconds) * time.Second
	}
	if retryAt, err := http.ParseTime(retryAfter); err == nil {
		if cooldown := time.Until(retryAt); cooldown > 0 {
			return cooldown
		}
	}
	return fallback
}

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

// friendlyGeminiError converts a raw Gemini error into a user-safe message
// that does not leak URLs, connection details, or internal error text to the UI.
func friendlyGeminiError(err error) string {
	if err == nil {
		return ""
	}
	detail := strings.ToLower(err.Error())
	switch {
	case strings.Contains(detail, "context canceled"):
		return "AI analysis was interrupted"
	case strings.Contains(detail, "context deadline"), strings.Contains(detail, "deadline exceeded"), strings.Contains(detail, "timeout"):
		return "AI analysis timed out"
	case strings.Contains(detail, "connection refused"), strings.Contains(detail, "no such host"), strings.Contains(detail, "network is unreachable"), strings.Contains(detail, "i/o timeout"):
		return "AI service is temporarily unavailable"
	case strings.Contains(detail, "unauthorized"), strings.Contains(detail, "401"), strings.Contains(detail, "403"):
		return "AI service is not configured"
	default:
		return "AI analysis failed"
	}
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
	if disabled, reason := IsAIDisabled(); disabled {
		return OutagePlan{}, fmt.Errorf("%s", reason)
	}
	apiKey := geminiAPIKey()
	if apiKey == "" {
		return OutagePlan{}, fmt.Errorf("Gemini API key is not configured")
	}
	stack := "The demo system is NovaStore: a Kubernetes deployment with 1-2 demo-store pods, a reverse proxy, frontend API, cart, payment, and SQLite database. Only NovaStore demo-store pod restarts are currently executable."
	prompt := fmt.Sprintf(`You are generating a safe outage scenario for a live Kubernetes demo. Use only this stack: %s
Choose exactly one permitted scenario: Minor/Slow checkout response, Moderate/Checkout process panic, Major/NovaStore replica failure, Critical/Region-level service degradation, or Catastrophic/Complete NovaStore outage.
Respond ONLY with valid JSON matching {"severity":"Minor|Moderate|Major|Critical|Catastrophic","scenario":"exact permitted scenario name","target":"demo-store","reason":"one concrete sentence based only on the permitted scenario"}.
Do not invent components, credentials, external dependencies, or destructive actions outside the permitted stack.`, stack)
	body, _ := json.Marshal(map[string]any{
		"contents":         []map[string]any{{"parts": []map[string]string{{"text": prompt}}}},
		"generationConfig": map[string]any{"responseMimeType": "application/json"},
	})

	pool := GetModelsPool()
	var lastErr error
	for attempt := 0; attempt < len(pool); attempt++ {
		model := CurrentGeminiModel()
		url := "https://generativelanguage.googleapis.com/v1beta/models/" + model + ":generateContent?key=" + apiKey
		req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
		if err != nil {
			return OutagePlan{}, err
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			if isRetryableGeminiError(0, nil, err) {
				nextModel, rotErr := MarkModelUnavailable(model)
				if rotErr != nil {
					return OutagePlan{}, rotErr
				}
				log.Printf("Gemini model %s temporarily unavailable; automatically switching to %s", model, nextModel)
				continue
			}
			return OutagePlan{}, redactGeminiError(err)
		}

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			rawBody, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
			resp.Body.Close()
			if isRetryableGeminiError(resp.StatusCode, rawBody, nil) {
				nextModel, rotErr := MarkModelUnavailable(model, geminiRetryCooldown(resp.StatusCode, resp.Header.Get("Retry-After")))
				if rotErr != nil {
					return OutagePlan{}, rotErr
				}
				log.Printf("Gemini model %s temporarily unavailable (HTTP %d); automatically switching to %s", model, resp.StatusCode, nextModel)
				continue
			}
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
		decodeErr := json.NewDecoder(resp.Body).Decode(&raw)
		resp.Body.Close()
		if decodeErr != nil {
			return OutagePlan{}, decodeErr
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
	if lastErr != nil {
		return OutagePlan{}, lastErr
	}
	return OutagePlan{}, errors.New(aiDisabledReason)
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
	if disabled, reason := IsAIDisabled(); disabled {
		diag := fallbackDiagnosis(telemetry)
		diag.Reasoning = reason + "; using deterministic fallback analysis"
		return diag
	}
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

	pool := GetModelsPool()
	for attempt := 0; attempt < len(pool); attempt++ {
		model := CurrentGeminiModel()
		url := "https://generativelanguage.googleapis.com/v1beta/models/" + model + ":streamGenerateContent?alt=sse&key=" + apiKey
		req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
		if err != nil {
			return fallbackDiagnosis(telemetry)
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			if isRetryableGeminiError(0, nil, err) {
				nextModel, rotErr := MarkModelUnavailable(model)
				if rotErr != nil {
					diag := fallbackDiagnosis(telemetry)
					diag.Reasoning = aiDisabledReason + "; using deterministic fallback analysis"
					return diag
				}
				log.Printf("Gemini model %s temporarily unavailable; automatically switching to %s", model, nextModel)
				continue
			}
			safeErr := redactGeminiError(err)
			return Diagnosis{RootCause: "LLM request failed", Action: "none", Reasoning: friendlyGeminiError(safeErr), Provider: "gemini-error"}
		}

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			rawBody, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
			resp.Body.Close()
			if isRetryableGeminiError(resp.StatusCode, rawBody, nil) {
				nextModel, rotErr := MarkModelUnavailable(model, geminiRetryCooldown(resp.StatusCode, resp.Header.Get("Retry-After")))
				if rotErr != nil {
					diag := fallbackDiagnosis(telemetry)
					diag.Reasoning = aiDisabledReason + "; using deterministic fallback analysis"
					return diag
				}
				log.Printf("Gemini model %s temporarily unavailable (HTTP %d); automatically switching to %s", model, resp.StatusCode, nextModel)
				continue
			}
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
				if part.Text == "" {
					continue
				}
				if part.Thought {
					thinkingParts = append(thinkingParts, part.Text)
					if len(onThinking) > 0 && onThinking[0] != nil {
						onThinking[0](strings.TrimSpace(strings.Join(thinkingParts, "")))
					}
				} else {
					responseParts = append(responseParts, part.Text)
				}
			}
		}
		scanErr := scanner.Err()
		resp.Body.Close()
		if scanErr != nil {
			return Diagnosis{RootCause: "Gemini thinking stream failed", Action: "none", Reasoning: friendlyGeminiError(scanErr), Provider: "gemini-error"}
		}

		thinkingStr := strings.TrimSpace(strings.Join(thinkingParts, ""))
		responseStr := strings.TrimSpace(strings.Join(responseParts, ""))
		var diag Diagnosis
		if err := json.Unmarshal([]byte(responseStr), &diag); err != nil {
			return Diagnosis{
				RootCause: "Gemini returned invalid structured output",
				Action:    "none",
				Reasoning: err.Error(),
				Provider:  "gemini-error",
				Thinking:  thinkingStr,
				Response:  responseStr,
			}
		}
		if diag.Thinking == "" {
			diag.Thinking = thinkingStr
		}
		diag.Response = responseStr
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

	diag := fallbackDiagnosis(telemetry)
	diag.Reasoning = aiDisabledReason + "; using deterministic fallback analysis"
	return diag
}
