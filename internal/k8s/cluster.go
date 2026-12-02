package k8s

import (
	"context"
	"fmt"
	"hash/fnv"
	"sort"
	"strings"
	"time"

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

type EventStatus struct {
	Type      string `json:"type"`
	Reason    string `json:"reason"`
	Message   string `json:"message"`
	Count     int32  `json:"count"`
	Timestamp string `json:"timestamp"`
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

// NewStandalone returns a Client that operates in standalone demo mode without a Kubernetes cluster.
func NewStandalone() *Client {
	return &Client{}
}

func (c *Client) ListPods(ctx context.Context, namespace string) ([]PodStatus, error) {
	if c.cs == nil {
		return []PodStatus{
			{Name: "fieldworks-store-7d9f4b6c8-x9k2m", DisplayName: HumanPodName("fieldworks-store-7d9f4b6c8-x9k2m"), Phase: "Running", Restarts: 0, Ready: true, ReadyContainers: 1, TotalContainers: 1},
			{Name: "opspilot-server-5c8b7f4d-m3p9q", DisplayName: HumanPodName("opspilot-server-5c8b7f4d-m3p9q"), Phase: "Running", Restarts: 0, Ready: true, ReadyContainers: 1, TotalContainers: 1},
		}, nil
	}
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
	if c.cs == nil {
		return nil
	}
	return c.cs.CoreV1().Pods(namespace).Delete(ctx, name, metav1.DeleteOptions{})
}

func (c *Client) GetPodLogs(ctx context.Context, namespace, name string, tailLines int64) (string, error) {
	if c.cs == nil {
		return fmt.Sprintf("[%s] standalone mode: pod %s/%s healthy\n", time.Now().UTC().Format(time.RFC3339), namespace, name), nil
	}
	options := &corev1.PodLogOptions{TailLines: &tailLines}
	stream, err := c.cs.CoreV1().Pods(namespace).GetLogs(name, options).Stream(ctx)
	if err != nil {
		return "", err
	}
	defer stream.Close()
	var builder strings.Builder
	buffer := make([]byte, 16*1024)
	for {
		n, readErr := stream.Read(buffer)
		if n > 0 {
			builder.Write(buffer[:n])
			if builder.Len() >= 64*1024 {
				break
			}
		}
		if readErr != nil {
			break
		}
	}
	return builder.String(), nil
}

func (c *Client) ListEvents(ctx context.Context, namespace, podName string) ([]EventStatus, error) {
	if c.cs == nil {
		return []EventStatus{{Type: "Normal", Reason: "Started", Message: "Standalone demo mode active", Count: 1, Timestamp: time.Now().UTC().Format(time.RFC3339)}}, nil
	}
	events, err := c.cs.CoreV1().Events(namespace).List(ctx, metav1.ListOptions{FieldSelector: "involvedObject.name=" + podName})
	if err != nil {
		return nil, err
	}
	out := make([]EventStatus, 0, len(events.Items))
	for _, event := range events.Items {
		timestamp := event.LastTimestamp.Time
		if timestamp.IsZero() {
			timestamp = event.EventTime.Time
		}
		out = append(out, EventStatus{
			Type: event.Type, Reason: event.Reason, Message: event.Message, Count: event.Count,
			Timestamp: timestamp.UTC().Format(time.RFC3339),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Timestamp > out[j].Timestamp })
	return out, nil
}

func (c *Client) ScaleDeployment(ctx context.Context, namespace, name string, replicas int32) error {
	if c.cs == nil {
		return nil
	}
	deployment, err := c.cs.AppsV1().Deployments(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return err
	}
	deployment.Spec.Replicas = &replicas
	_, err = c.cs.AppsV1().Deployments(namespace).Update(ctx, deployment, metav1.UpdateOptions{})
	return err
}

func HumanPodName(hostname string) string {
	adjectives := []string{"Amber", "Autumn", "Cedar", "Copper", "Golden", "Mossy", "North", "River", "Silver", "Willow"}
	nouns := []string{"Badger", "Falcon", "Fox", "Harbor", "Heron", "Lantern", "Oak", "Pine", "Robin", "Trail"}
	h := fnv.New32a()
	_, _ = h.Write([]byte(hostname))
	n := h.Sum32()
	return adjectives[n%uint32(len(adjectives))] + " " + nouns[(n>>8)%uint32(len(nouns))]
}
