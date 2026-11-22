package main

import (
	"os"
	"path/filepath"
	"testing"

	"opspilot/internal/ai"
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
