package k8s

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	autoscalingv1 "k8s.io/api/autoscaling/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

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

func TestScaleDeploymentUsesScaleSubresource(t *testing.T) {
	const scalePath = "/apis/apps/v1/namespaces/default/deployments/demo-store/scale"
	methods := make([]string, 0, 2)
	var updatedReplicas int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != scalePath {
			t.Errorf("request path = %q, want %q", r.URL.Path, scalePath)
		}
		methods = append(methods, r.Method)
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodGet:
			_ = json.NewEncoder(w).Encode(&autoscalingv1.Scale{
				TypeMeta:   metav1.TypeMeta{APIVersion: "autoscaling/v1", Kind: "Scale"},
				ObjectMeta: metav1.ObjectMeta{Name: "demo-store", Namespace: "default"},
				Spec:       autoscalingv1.ScaleSpec{Replicas: 1},
			})
		case http.MethodPut:
			var scale autoscalingv1.Scale
			if err := json.NewDecoder(r.Body).Decode(&scale); err != nil {
				t.Errorf("decode scale update: %v", err)
				return
			}
			updatedReplicas = scale.Spec.Replicas
			_ = json.NewEncoder(w).Encode(&scale)
		default:
			t.Errorf("unexpected request method %q", r.Method)
		}
	}))
	defer server.Close()

	clientset, err := kubernetes.NewForConfig(&rest.Config{
		Host: server.URL,
		ContentConfig: rest.ContentConfig{
			ContentType:        "application/json",
			AcceptContentTypes: "application/json",
		},
	})
	if err != nil {
		t.Fatalf("NewForConfig() error = %v", err)
	}
	client := &Client{cs: clientset}
	if err := client.ScaleDeployment(context.Background(), "default", "demo-store", 2); err != nil {
		t.Fatalf("ScaleDeployment() error = %v", err)
	}
	if len(methods) != 2 || methods[0] != http.MethodGet || methods[1] != http.MethodPut {
		t.Fatalf("scale requests = %v, want [GET PUT]", methods)
	}
	if updatedReplicas != 2 {
		t.Fatalf("updated replicas = %d, want 2", updatedReplicas)
	}
}
