package k8s

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDockerComposeListsStoreFromLiveHealth(t *testing.T) {
	healthy := true
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/status" {
			t.Errorf("health request path = %q, want /api/status", r.URL.Path)
		}
		if !healthy {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	}))
	defer server.Close()

	client := NewDockerCompose(server.URL)
	pods, err := client.ListPods(context.Background(), "default")
	if err != nil {
		t.Fatalf("ListPods() error = %v", err)
	}
	if len(pods) != 1 || pods[0].Name != "demo-store-docker" || !pods[0].Ready {
		t.Fatalf("healthy Docker Compose status = %+v", pods)
	}
	if pods[0].RestartsKnown {
		t.Fatal("Docker Engine restart count should be marked unavailable")
	}
	if client.RuntimeName() != "Docker Compose" || client.MinimumReadyStoreCopies() != 1 {
		t.Fatalf("runtime = %q, minimum healthy copies = %d", client.RuntimeName(), client.MinimumReadyStoreCopies())
	}
	if err := client.DeletePod(context.Background(), "default", pods[0].Name); err == nil {
		t.Fatal("Docker Compose mode must not pretend to delete a pod")
	}
	if err := client.ScaleDeployment(context.Background(), "default", "demo-store", 2); err == nil {
		t.Fatal("Docker Compose mode must not pretend to scale a Deployment")
	}

	healthy = false
	pods, err = client.ListPods(context.Background(), "default")
	if err != nil {
		t.Fatalf("ListPods() during outage error = %v", err)
	}
	if len(pods) != 1 || pods[0].Ready || pods[0].Phase != "Unavailable" {
		t.Fatalf("unhealthy Docker Compose status = %+v", pods)
	}
}

func TestHumanPodNameIsStable(t *testing.T) {
	name := "demo-store-abc123"
	if HumanPodName(name) != HumanPodName(name) {
		t.Fatal("human pod name should be stable")
	}
}

func TestHumanPodNameDoesNotReturnInput(t *testing.T) {
	name := "demo-store-abc123"
	if HumanPodName(name) == name {
		t.Fatal("human pod name should be friendly, not a raw Kubernetes name")
	}
}

func TestStandaloneClientReturnsHealthyPods(t *testing.T) {
	c := NewStandalone()
	pods, err := c.ListPods(t.Context(), "default")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(pods) == 0 {
		t.Fatal("expected at least one simulated pod in standalone mode")
	}
	for _, p := range pods {
		if !p.Ready || p.Phase != "Running" {
			t.Fatalf("expected pod %s to be Running and Ready", p.Name)
		}
	}
}
