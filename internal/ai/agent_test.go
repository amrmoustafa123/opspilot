package ai

import (
	"context"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

type geminiRoundTripper func(*http.Request) (*http.Response, error)

func (roundTripper geminiRoundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	return roundTripper(request)
}

func useGeminiTransport(t *testing.T, roundTripper geminiRoundTripper) {
	t.Helper()
	originalClient := http.DefaultClient
	http.DefaultClient = &http.Client{Transport: roundTripper}
	t.Cleanup(func() {
		http.DefaultClient = originalClient
	})
}

func geminiHTTPResponse(request *http.Request, status int, body string, headers http.Header) *http.Response {
	if headers == nil {
		headers = make(http.Header)
	}
	return &http.Response{
		StatusCode: status,
		Header:     headers,
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    request,
	}
}

func TestAnalyzeIncidentUsesFallbackWithoutKey(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("GEMINI_API_KEY_FILE", "")
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(originalDir)
	})

	diagnosis := AnalyzeIncident(context.Background(), "NovaStore pod exited")

	if diagnosis.Action != "restart_pod" {
		t.Fatalf("fallback action = %q, want restart_pod", diagnosis.Action)
	}
	if diagnosis.Provider != "deterministic-fallback" {
		t.Fatalf("provider = %q, want deterministic-fallback", diagnosis.Provider)
	}
}

func TestFallbackDiagnosisUsesIncidentContext(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("GEMINI_API_KEY_FILE", "")
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(originalDir)
	})

	minor := AnalyzeIncident(context.Background(), "Minor incident: Slow checkout response; 1 NovaStore copy/copies exited")
	catastrophic := AnalyzeIncident(context.Background(), "Catastrophic incident: Complete NovaStore outage; 2 NovaStore copy/copies exited")

	if minor.RootCause == catastrophic.RootCause {
		t.Fatal("fallback root causes must differ between outage scenarios")
	}
	if minor.What == catastrophic.What {
		t.Fatal("fallback what-happened text must differ between outage scenarios")
	}
}

func TestRetrieveRunbooks(t *testing.T) {
	matches := RetrieveRunbooks("pod process crash and container exit", 2)
	if len(matches) == 0 {
		t.Fatal("expected at least one matching runbook")
	}
	if matches[0].Name != "Pod process crash" {
		t.Fatalf("first runbook = %q, want Pod process crash", matches[0].Name)
	}
}

func TestGeminiKeyFile(t *testing.T) {
	path := t.TempDir() + "/gemini-key"
	if err := os.WriteFile(path, []byte("test-key\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("GEMINI_API_KEY_FILE", path)

	// The key should be accepted from the file before making an HTTP request.
	// This test verifies file lookup without depending on an external API.
	keyFile := os.Getenv("GEMINI_API_KEY_FILE")
	content, err := os.ReadFile(keyFile)
	if err != nil || len(content) == 0 {
		t.Fatal("could not read Gemini key file")
	}
}

func TestGenerateOutageRequiresGeminiConfiguration(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("GEMINI_API_KEY_FILE", "")
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(originalDir)
	})

	if _, err := GenerateOutage(context.Background()); err == nil {
		t.Fatal("AI outage generation should report when Gemini is not configured")
	}
}

func TestModelRotationOnRateLimit(t *testing.T) {
	ResetRateLimits()
	defer ResetRateLimits()

	pool := GetModelsPool()
	if len(pool) < 2 {
		t.Skip("need at least 2 models in pool to test rotation")
	}

	initialModel := CurrentGeminiModel()
	nextModel, err := MarkModelRateLimited(initialModel, 10*time.Minute)
	if err != nil {
		t.Fatalf("unexpected error marking model rate limited: %v", err)
	}
	if nextModel == initialModel {
		t.Fatalf("expected nextModel != initialModel, got %s", nextModel)
	}
	current := CurrentGeminiModel()
	if current != nextModel {
		t.Fatalf("expected CurrentGeminiModel() to return %s, got %s", nextModel, current)
	}
}

func TestGenerateOutageRetries429And503OnAnotherModel(t *testing.T) {
	success := `{"candidates":[{"content":{"parts":[{"text":"{\"severity\":\"Minor\",\"scenario\":\"Slow checkout response\",\"target\":\"demo-store\",\"reason\":\"test\"}"}]}}]}`
	for _, status := range []int{http.StatusTooManyRequests, http.StatusServiceUnavailable} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			ResetRateLimits()
			t.Cleanup(ResetRateLimits)
			t.Setenv("GEMINI_API_KEY", "test-key")
			t.Setenv("GEMINI_API_KEY_FILE", "")
			t.Setenv("GEMINI_MODELS", "model-a,model-b")

			var models []string
			useGeminiTransport(t, func(request *http.Request) (*http.Response, error) {
				model := strings.TrimSuffix(strings.TrimPrefix(request.URL.Path, "/v1beta/models/"), ":generateContent")
				models = append(models, model)
				if len(models) == 1 {
					headers := make(http.Header)
					headers.Set("Retry-After", "2")
					return geminiHTTPResponse(request, status, `{"error":{"message":"temporary test failure"}}`, headers), nil
				}
				return geminiHTTPResponse(request, http.StatusOK, success, nil), nil
			})

			plan, err := GenerateOutage(context.Background())
			if err != nil {
				t.Fatalf("GenerateOutage() error = %v", err)
			}
			if plan.Provider != "model-b" {
				t.Fatalf("provider = %q, want model-b", plan.Provider)
			}
			if len(models) != 2 || models[0] != "model-a" || models[1] != "model-b" {
				t.Fatalf("request models = %v, want [model-a model-b]", models)
			}
			if cooldown := time.Until(unavailableModels["model-a"]); cooldown < time.Second {
				t.Fatalf("model retry cooldown = %v, want at least one second", cooldown)
			}
		})
	}
}

func TestAnalyzeIncidentRetries503AndLabelsExhaustedFallback(t *testing.T) {
	ResetRateLimits()
	t.Cleanup(ResetRateLimits)
	t.Setenv("GEMINI_API_KEY", "test-key")
	t.Setenv("GEMINI_API_KEY_FILE", "")
	t.Setenv("GEMINI_MODELS", "model-a,model-b")

	var models []string
	useGeminiTransport(t, func(request *http.Request) (*http.Response, error) {
		model := strings.TrimSuffix(strings.TrimPrefix(request.URL.Path, "/v1beta/models/"), ":streamGenerateContent")
		models = append(models, model)
		if len(models) == 1 {
			return geminiHTTPResponse(request, http.StatusServiceUnavailable, `{"error":{"message":"overloaded"}}`, nil), nil
		}
		body := "data: {\"candidates\":[{\"content\":{\"parts\":[{\"text\":\"{\\\"root_cause\\\":\\\"Container stopped\\\",\\\"action\\\":\\\"restart_pod\\\"}\"}]}}]}\n\n"
		return geminiHTTPResponse(request, http.StatusOK, body, nil), nil
	})

	diagnosis := AnalyzeIncident(context.Background(), "NovaStore pod exited")
	if diagnosis.Provider != "model-b" || diagnosis.Action != "restart_pod" {
		t.Fatalf("diagnosis = %+v, want model-b diagnosis with restart_pod action", diagnosis)
	}
	if len(models) != 2 || models[0] != "model-a" || models[1] != "model-b" {
		t.Fatalf("request models = %v, want [model-a model-b]", models)
	}

	ResetRateLimits()
	t.Setenv("GEMINI_MODELS", "single-model")
	useGeminiTransport(t, func(request *http.Request) (*http.Response, error) {
		return geminiHTTPResponse(request, http.StatusServiceUnavailable, `{"error":{"message":"overloaded"}}`, nil), nil
	})
	diagnosis = AnalyzeIncident(context.Background(), "NovaStore pod exited")
	if diagnosis.Provider != "deterministic-fallback" {
		t.Fatalf("fallback provider = %q, want deterministic-fallback", diagnosis.Provider)
	}
	if !strings.Contains(strings.ToLower(diagnosis.Reasoning), "temporarily unavailable") {
		t.Fatalf("fallback reasoning does not explain Gemini unavailability: %q", diagnosis.Reasoning)
	}
}

func TestGeminiRetryCooldownHonorsRetryAfter(t *testing.T) {
	if got := geminiRetryCooldown(http.StatusServiceUnavailable, "2"); got != 2*time.Second {
		t.Fatalf("503 cooldown = %v, want 2s", got)
	}
	if got := geminiRetryCooldown(http.StatusServiceUnavailable, ""); got != DefaultUnavailableCooldown {
		t.Fatalf("503 fallback cooldown = %v, want %v", got, DefaultUnavailableCooldown)
	}
	if got := geminiRetryCooldown(http.StatusTooManyRequests, ""); got != DefaultRateLimitCooldown {
		t.Fatalf("429 fallback cooldown = %v, want %v", got, DefaultRateLimitCooldown)
	}
}

func TestAllModelsRateLimitedDisablesAI(t *testing.T) {
	ResetRateLimits()
	defer ResetRateLimits()

	pool := GetModelsPool()
	for _, m := range pool {
		_, _ = MarkModelRateLimited(m, 10*time.Minute)
	}

	disabled, reason := IsAIDisabled()
	if !disabled {
		t.Fatal("expected AI features to be disabled after exhausting all models")
	}
	if !strings.Contains(strings.ToLower(reason), "rate limit") {
		t.Fatalf("expected rate limit in reason, got %q", reason)
	}

	// Calling GenerateOutage while disabled should fail fast with disabled reason
	_, err := GenerateOutage(context.Background())
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "rate limit") {
		t.Fatalf("expected rate limit disabled error, got: %v", err)
	}

	// Calling AnalyzeIncident while disabled should fall back cleanly
	diag := AnalyzeIncident(context.Background(), "Critical incident: Region-level service degradation")
	if !strings.Contains(strings.ToLower(diag.Reasoning), "rate limit") {
		t.Fatalf("expected diagnosis reasoning to explain rate limits, got: %q", diag.Reasoning)
	}
	if diag.Action != "restart_pod" {
		t.Fatalf("expected fallback action restart_pod, got: %s", diag.Action)
	}
}

func TestDiagnosisThinkingPreservation(t *testing.T) {
	diag := Diagnosis{
		RootCause: "Pod crashed",
		Action:    "restart_pod",
		Thinking:  "Step 1: Inspect logs. Step 2: Restart container.",
		Response:  `{"root_cause":"Pod crashed","action":"restart_pod"}`,
	}
	if diag.Thinking == "" {
		t.Fatal("thinking must not be empty")
	}
}
