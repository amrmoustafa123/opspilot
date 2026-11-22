package k8s

import (
	"context"
	"fmt"
	"hash/fnv"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

type PodStatus struct {
	Name            string `json:"name"`
	DisplayName     string `json:"display_name"`
	Phase           string `json:"phase"`
	Restarts        int32  `json:"restarts"`
	Ready           bool   `json:"ready"`
	ReadyContainers int    `json:"ready_containers"`
	TotalContainers int    `json:"total_containers"`
}

type Client struct {
	cs *kubernetes.Clientset
}

func NewInCluster() (*Client, error) {
	cfg, err := rest.InClusterConfig()
	if err != nil {
		return nil, fmt.Errorf("in-cluster config: %w", err)
	}
	cs, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("clientset: %w", err)
	}
	return &Client{cs: cs}, nil
}

func (c *Client) ListPods(ctx context.Context, namespace string) ([]PodStatus, error) {
	pods, err := c.cs.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	var out []PodStatus
	for _, p := range pods.Items {
		var restarts int32
		readyContainers := 0
		for _, cs := range p.Status.ContainerStatuses {
			restarts += cs.RestartCount
			if cs.Ready {
				readyContainers++
			}
		}
		out = append(out, PodStatus{
			Name:            p.Name,
			DisplayName:     HumanPodName(p.Name),
			Phase:           string(p.Status.Phase),
			Restarts:        restarts,
			Ready:           p.Status.Phase == corev1.PodRunning && len(p.Status.ContainerStatuses) == readyContainers && len(p.Status.ContainerStatuses) > 0,
			ReadyContainers: readyContainers,
			TotalContainers: len(p.Status.ContainerStatuses),
		})
	}
	return out, nil
}

func (c *Client) DeletePod(ctx context.Context, namespace, name string) error {
	return c.cs.CoreV1().Pods(namespace).Delete(ctx, name, metav1.DeleteOptions{})
}

func HumanPodName(hostname string) string {
	adjectives := []string{"Amber", "Autumn", "Cedar", "Copper", "Golden", "Mossy", "North", "River", "Silver", "Willow"}
	nouns := []string{"Badger", "Falcon", "Fox", "Harbor", "Heron", "Lantern", "Oak", "Pine", "Robin", "Trail"}
	h := fnv.New32a()
	_, _ = h.Write([]byte(hostname))
	n := h.Sum32()
	return adjectives[n%uint32(len(adjectives))] + " " + nouns[(n>>8)%uint32(len(nouns))]
}
