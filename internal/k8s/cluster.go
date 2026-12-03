package k8s

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"net/http"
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
	RestartsKnown   bool   `json:"restarts_known"`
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
	cs       *kubernetes.Clientset
	storeURL string
	http     *http.Client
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

func NewDockerCompose(storeURL string) *Client {
	return &Client{
		storeURL: strings.TrimRight(storeURL, "/"),
		http:     &http.Client{Timeout: time.Second},
	}
}

func (c *Client) IsDockerCompose() bool {
	return c.cs == nil
}

func (c *Client) RuntimeName() string {
	if c.IsDockerCompose() {
		return "Docker Compose"
	}
	return "Kubernetes"
}

func (c *Client) MinimumReadyStoreCopies() int {
	if c.IsDockerCompose() {
		return 1
	}
	return 2
}

func (c *Client) ListPods(ctx context.Context, namespace string) ([]PodStatus, error) {
	if c.cs == nil {
		ready := false
		if c.storeURL != "" {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.storeURL+"/api/status", nil)
			if err != nil {
				return nil, fmt.Errorf("create Docker Compose store health request: %w", err)
			}
			resp, err := c.http.Do(req)
			if err == nil {
				ready = resp.StatusCode >= http.StatusOK && resp.StatusCode < http.StatusMultipleChoices
				_ = resp.Body.Close()
			}
		}
		phase := "Unavailable"
		readyContainers := 0
		if ready {
			phase = "Running"
			readyContainers = 1
		}
		return []PodStatus{
			{Name: "demo-store-docker", DisplayName: "NovaStore", Phase: phase, ReadyContainers: readyContainers, TotalContainers: 1, Ready: ready},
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
			RestartsKnown:   true,
			Ready:           p.Status.Phase == corev1.PodRunning && len(p.Status.ContainerStatuses) == readyContainers && len(p.Status.ContainerStatuses) > 0,
			ReadyContainers: readyContainers,
			TotalContainers: len(p.Status.ContainerStatuses),
		})
	}
	return out, nil
}

func (c *Client) DeletePod(ctx context.Context, namespace, name string) error {
	if c.cs == nil {
		return errors.New("pod deletion is unavailable in Docker Compose mode; the configured container restart policy handles process recovery")
	}
	return c.cs.CoreV1().Pods(namespace).Delete(ctx, name, metav1.DeleteOptions{})
}

func (c *Client) GetPodLogs(ctx context.Context, namespace, name string, tailLines int64) (string, error) {
	if c.cs == nil {
		return "", errors.New("container logs are not exposed to OpsPilot in Docker Compose mode")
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
		return nil, errors.New("Kubernetes events are unavailable in Docker Compose mode")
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
		return errors.New("replica scaling is unavailable in Docker Compose mode")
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
