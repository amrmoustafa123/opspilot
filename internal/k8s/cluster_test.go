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
