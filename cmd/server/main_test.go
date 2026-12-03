package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"opspilot/internal/ai"
	"opspilot/internal/k8s"
)

func TestSaveAndLoadIncidentHistory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "incidents.json")
	incidentsMu.Lock()
	incidents = []Incident{{
		ID: "INC-TEST", Status: "Recovered", AutoHealed: true,
		Diagnosis: ai.Diagnosis{Action: "restart_pod", Provider: "deterministic-fallback"},
	}}
	totalIncidents = 1
	resolvedIncidents = 1
	incidentsMu.Unlock()

	if err := saveIncidentHistory(path); err != nil {
		t.Fatal(err)
	}
	payload, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(payload) == 0 {
		t.Fatal("incident history file is empty")
	}

	incidentsMu.Lock()
	incidents = nil
	totalIncidents = 0
	resolvedIncidents = 0
	incidentsMu.Unlock()
	loadIncidentHistory(path)

	incidentsMu.RLock()
	defer incidentsMu.RUnlock()
	if len(incidents) != 1 || incidents[0].ID != "INC-TEST" {
		t.Fatalf("loaded incidents = %+v", incidents)
	}
}

func TestLoadIncidentHistoryReconcilesContradictoryStatus(t *testing.T) {
	path := filepath.Join(t.TempDir(), "incidents.json")
	payload := []byte(`[{"id":"INC-OLD","status":"Recovered","auto_healed":false}]`)
	if err := os.WriteFile(path, payload, 0600); err != nil {
		t.Fatal(err)
	}

	incidentsMu.Lock()
	incidents = nil
	totalIncidents = 0
	resolvedIncidents = 0
	incidentsMu.Unlock()

	loadIncidentHistory(path)

	incidentsMu.RLock()
	defer incidentsMu.RUnlock()
	if len(incidents) != 1 {
		t.Fatalf("loaded incident count = %d", len(incidents))
	}
	if incidents[0].Status != "Remediation blocked" {
		t.Fatalf("status = %q, want Remediation blocked", incidents[0].Status)
	}
}

func TestLoadIncidentHistoryPreservesRecoveryWhenDiagnosisFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "incidents.json")
	payload := []byte(`[{"id":"INC-DIAGNOSIS-FAILED","target_pod":"demo-store-docker","scenario":"Slow checkout response","status":"Recovered","auto_healed":true,"diagnosis":{"action":"none"}}]`)
	if err := os.WriteFile(path, payload, 0600); err != nil {
		t.Fatal(err)
	}

	incidentsMu.Lock()
	incidents = nil
	totalIncidents = 0
	resolvedIncidents = 0
	incidentsMu.Unlock()

	loadIncidentHistory(path)

	incidentsMu.RLock()
	defer incidentsMu.RUnlock()
	if len(incidents) != 1 || !incidents[0].AutoHealed || incidents[0].Status != "Recovered" {
		t.Fatalf("diagnosis failure erased verified recovery: %+v", incidents)
	}
}

func TestReconcileRecoveredIncidents(t *testing.T) {
	incidentsMu.Lock()
	incidents = []Incident{{
		ID: "INC-RECOVERED", TargetPod: "demo-store-old", Status: "Remediation blocked",
	}}
	resolvedIncidents = 0
	incidentsMu.Unlock()

	pods := []k8s.PodStatus{
		{Name: "demo-store-new-a", Ready: true},
		{Name: "demo-store-new-b", Ready: true},
		{Name: "opspilot-control", Ready: true},
	}
	if !reconcileRecoveredIncidents(pods, 2) {
		t.Fatal("healthy store replicas should reconcile blocked incident")
	}

	incidentsMu.RLock()
	defer incidentsMu.RUnlock()
	if !incidents[0].AutoHealed || incidents[0].Status != "Recovered" {
		t.Fatalf("reconciled incident = %+v", incidents[0])
	}
	if resolvedIncidents != 1 {
		t.Fatalf("resolvedIncidents = %d, want 1", resolvedIncidents)
	}
}

func TestReconcileRecoveredIncidentsDoesNotRecoverGenerationFailure(t *testing.T) {
	incidentsMu.Lock()
	incidents = []Incident{{
		ID: "INC-GENERATION-FAILED", Status: "Recovered", AutoHealed: true,
		Scenario:  "AI outage generation failed",
		Diagnosis: ai.Diagnosis{Action: "none"},
	}}
	resolvedIncidents = 0
	incidentsMu.Unlock()

	pods := []k8s.PodStatus{
		{Name: "demo-store-new-a", Ready: true},
		{Name: "demo-store-new-b", Ready: true},
	}
	reconciled := reconcileRecoveredIncidents(pods, 2)
	if !reconciled {
		t.Fatal("incorrectly resolved generation failure should be normalized")
	}

	incidentsMu.RLock()
	defer incidentsMu.RUnlock()
	if incidents[0].AutoHealed || incidents[0].Status == "Recovered" {
		t.Fatalf("generation failure was marked recovered: %+v", incidents[0])
	}
	if resolvedIncidents != 0 {
		t.Fatalf("resolvedIncidents = %d, want 0", resolvedIncidents)
	}
}

func TestReconcileDockerComposeRecoveryWithOneHealthyStore(t *testing.T) {
	incidentsMu.Lock()
	incidents = []Incident{{ID: "INC-DOCKER", TargetPod: "demo-store-docker", Status: "Remediation blocked"}}
	resolvedIncidents = 0
	incidentsMu.Unlock()

	if !reconcileRecoveredIncidents([]k8s.PodStatus{{Name: "demo-store-docker", Ready: true}}, 1) {
		t.Fatal("one healthy Docker Compose store should reconcile the incident")
	}

	incidentsMu.RLock()
	defer incidentsMu.RUnlock()
	if !incidents[0].AutoHealed || incidents[0].Status != "Recovered" {
		t.Fatalf("reconciled incident = %+v", incidents[0])
	}
}

func TestWaitForStoreRecoveryChecksBothHealthEndpoints(t *testing.T) {
	requests := map[string]int{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests[r.URL.Path]++
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	t.Setenv("STORE_URL", server.URL)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if !waitForStoreRecovery(ctx) {
		t.Fatal("healthy store endpoints were not accepted")
	}
	if requests["/api/status"] != 1 || requests["/api/products"] != 1 {
		t.Fatalf("health requests = %v, want status and products once each", requests)
	}
}

func TestWaitForStoreRecoveryRejectsUnavailableStore(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()
	t.Setenv("STORE_URL", server.URL)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if waitForStoreRecovery(ctx) {
		t.Fatal("unavailable store must not be reported as recovered")
	}
}

func TestWithSecurityHeadersDeniesPrivacySandboxFeatures(t *testing.T) {
	handler := withSecurityHeaders(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))

	policy := response.Header().Get("Permissions-Policy")
	for _, feature := range []string{
		"attribution-reporting",
		"browsing-topics",
		"join-ad-interest-group",
		"run-ad-auction",
		"private-aggregation",
		"interest-cohort",
	} {
		if !strings.Contains(policy, feature+"=()") {
			t.Errorf("Permissions-Policy missing denial for %s: %q", feature, policy)
		}
	}
}

func TestReverseChronologicalIncidents(t *testing.T) {
	ordered := reverseChronologicalIncidents([]Incident{
		{ID: "INC-OLDER", Timestamp: "17:46:10"},
		{ID: "INC-NEWER", Timestamp: "17:51:20"},
		{ID: "INC-MIDDLE", Timestamp: "17:47:15"},
	})

	if ordered[0].ID != "INC-NEWER" || ordered[1].ID != "INC-MIDDLE" || ordered[2].ID != "INC-OLDER" {
		t.Fatalf("incident order = %+v, want newest to oldest", ordered)
	}
}
