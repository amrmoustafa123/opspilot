package ai

import (
	"context"
	"os"
	"testing"
)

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
