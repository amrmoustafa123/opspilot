package k8s

import "testing"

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
