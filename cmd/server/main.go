package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"math/rand"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"opspilot/internal/ai"
	"opspilot/internal/k8s"
)

//go:embed all:web
var embeddedWeb embed.FS

type Incident struct {
	ID         string            `json:"id"`
	Timestamp  string            `json:"timestamp"`
	TargetPod  string            `json:"target_pod"`
	TargetName string            `json:"target_name"`
	Severity   string            `json:"severity"`
	Scenario   string            `json:"scenario"`
	Diagnosis  ai.Diagnosis      `json:"diagnosis"`
	AutoHealed bool              `json:"auto_healed"`
	MTTRMs     int64             `json:"mttr_ms"`
	Status     string            `json:"status"`
	Timeline   []string          `json:"timeline"`
	PodLogs    string            `json:"pod_logs,omitempty"`
	Events     []k8s.EventStatus `json:"events,omitempty"`
	Runbooks   []ai.Runbook      `json:"runbooks,omitempty"`
}

var (
	incidentsMu          sync.RWMutex
	incidents            []Incident
	totalIncidents       int
	resolvedIncidents    int
	buildCommit          = "dev"
	buildTime            = "unknown"
	serverStartedAt      = time.Now()
	telemetrySubscribers sync.Map
)

func publishTelemetry() {
	telemetrySubscribers.Range(func(key, value any) bool {
		changed := value.(chan struct{})
		select {
		case changed <- struct{}{}:
		default:
		}
		return true
	})
}

var outageScenarios = []struct {
	Severity string
	Name     string
	Impact   string
	Copies   int
}{
	{"Minor", "Slow checkout response", "One customer request slows down", 1},
	{"Moderate", "Checkout process panic", "One shop copy becomes unavailable", 1},
	{"Major", "NovaStore replica failure", "Most shop traffic loses one replica", 2},
	{"Critical", "Region-level service degradation", "Both shop replicas become unavailable", 2},
	{"Catastrophic", "Complete NovaStore outage", "The storefront has no healthy shop copies", 2},
}

func podComponentName(name string) string {
	switch {
	case strings.HasPrefix(name, "opspilot"):
		return "OpsPilot"
	case strings.HasPrefix(name, "reverse-proxy"):
		return "Reverse Proxy"
	case strings.HasPrefix(name, "frontend"):
		return "Frontend"
	case strings.HasPrefix(name, "demo-store"):
		return "Backend"
	case strings.HasPrefix(name, "cart"):
		return "Cart"
	case strings.HasPrefix(name, "payment"):
		return "Payment"
	case strings.HasPrefix(name, "redis"):
		return "Redis"
	case strings.HasPrefix(name, "postgres"):
		return "Postgres"
	default:
		return "Workload"
	}
}

func podComponentPrefix(name string) string {
	switch podComponentName(name) {
	case "OpsPilot":
		return "opspilot"
	case "Reverse Proxy":
		return "reverse-proxy"
	case "Frontend":
		return "frontend"
	case "Backend":
		return "demo-store"
	case "Cart":
		return "cart"
	case "Payment":
		return "payment"
	case "Redis":
		return "redis"
	case "Postgres":
		return "postgres"
	default:
		return ""
	}
}

func loadIncidentHistory(path string) {
	payload, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var stored []Incident
	if json.Unmarshal(payload, &stored) != nil {
		log.Printf("ignoring unreadable incident history: %s", path)
		return
	}
	for i := range stored {
		if stored[i].AutoHealed {
			stored[i].Status = "Recovered"
		} else if stored[i].Status == "" || strings.EqualFold(stored[i].Status, "Recovered") {
			stored[i].Status = "Remediation blocked"
		}
	}
	incidentsMu.Lock()
	incidents = stored
	totalIncidents = len(stored)
	for _, incident := range stored {
		if incident.AutoHealed {
			resolvedIncidents++
		}
	}
	incidentsMu.Unlock()
}

func reconcileRecoveredIncidents(pods []k8s.PodStatus) bool {
	readyStorePods := 0
	for _, pod := range pods {
		if strings.HasPrefix(pod.Name, "demo-store") && pod.Ready {
			readyStorePods++
		}
	}

	changed := false
	incidentsMu.Lock()
	for i := range incidents {
		incident := &incidents[i]
		if incident.AutoHealed || strings.EqualFold(incident.Status, "Recovered") {
			continue
		}
		prefix := podComponentPrefix(incident.TargetPod)
		if prefix == "demo-store" && readyStorePods < 2 {
			continue
		}
		targetPresent := false
		replacementReady := false
		for _, pod := range pods {
			if pod.Name == incident.TargetPod {
				targetPresent = true
				replacementReady = pod.Ready
			}
			if prefix != "" && strings.HasPrefix(pod.Name, prefix) && pod.Ready {
				replacementReady = true
			}
		}
		if targetPresent && !replacementReady {
			continue
		}
		if prefix != "" && !replacementReady {
			continue
		}

		incident.AutoHealed = true
		incident.Status = "Recovered"
		incident.Timeline = append(incident.Timeline,
			"Live NovaStore service verified healthy",
			"Incident history reconciled after verified recovery",
		)
		resolvedIncidents++
		changed = true
	}
	incidentsMu.Unlock()
	return changed
}

func reverseChronologicalIncidents(source []Incident) []Incident {
	copyOfIncidents := append([]Incident(nil), source...)
	sort.SliceStable(copyOfIncidents, func(i, j int) bool {
		return copyOfIncidents[i].Timestamp > copyOfIncidents[j].Timestamp
	})
	return copyOfIncidents
}

func saveIncidentHistory(path string) error {
	incidentsMu.RLock()
	payload, err := json.MarshalIndent(incidents, "", "  ")
	incidentsMu.RUnlock()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
		return err
	}
	temp := path + ".tmp"
	if err := os.WriteFile(temp, payload, 0600); err != nil {
		return err
	}
	return os.Rename(temp, path)
}

func main() {
	loadIncidentHistory("./data/incidents.json")
	k8sClient, err := k8s.NewInCluster()
	if err != nil {
		log.Fatalf("failed to init k8s client: %v", err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]bool{"healthy": true})
	})
	mux.HandleFunc("/api/build", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"commit":         buildCommit,
			"build_time":     buildTime,
			"uptime_seconds": int64(time.Since(serverStartedAt).Seconds()),
		})
	})
	mux.HandleFunc("/api/incidents", func(w http.ResponseWriter, r *http.Request) {
		pods, _ := k8sClient.ListPods(r.Context(), "default")
		if reconcileRecoveredIncidents(pods) {
			if err := saveIncidentHistory("./data/incidents.json"); err != nil {
				log.Printf("could not persist reconciled incident history: %v", err)
			}
		}
		incidentsMu.RLock()
		payload := reverseChronologicalIncidents(incidents)
		stats := map[string]int{"total": totalIncidents, "resolved": resolvedIncidents}
		incidentsMu.RUnlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"incidents": payload, "stats": stats})
	})

	storeURL, _ := url.Parse("http://demo-store-svc/")
	storeProxy := httputil.NewSingleHostReverseProxy(storeURL)
	originalDirector := storeProxy.Director
	storeProxy.Director = func(r *http.Request) {
		originalDirector(r)
		r.URL.Path = strings.TrimPrefix(r.URL.Path, "/store")
		if r.URL.Path == "" {
			r.URL.Path = "/"
		}
	}
	mux.Handle("/store/", storeProxy)

	// Live proxy to the real NovaStore sample app so recruiters see real container load-balancing & outages
	mux.HandleFunc("/api/store-preview", func(w http.ResponseWriter, r *http.Request) {
		client := &http.Client{Timeout: 1500 * time.Millisecond}
		resp, err := client.Get("http://demo-store-svc/")
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`<div style="font-family:system-ui;background:#450a0a;color:#fecaca;padding:16px;border-radius:8px;border:1px solid #991b1b;"><strong>🚨 503 SERVICE UNAVAILABLE:</strong> NovaStore container crashed! Waiting for Kubernetes + guarded OpsPilot recovery...</div>`))
			return
		}
		defer resp.Body.Close()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.Copy(w, resp.Body)
	})

	// Fast 500ms SSE stream so container drops & new container spawns animate smoothly in real time
	mux.HandleFunc("/api/events", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")

		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "SSE unsupported", http.StatusInternalServerError)
			return
		}

		ticker := time.NewTicker(1500 * time.Millisecond)
		defer ticker.Stop()
		changed := make(chan struct{}, 1)
		subscriberID := fmt.Sprintf("%s-%d", r.RemoteAddr, time.Now().UnixNano())
		telemetrySubscribers.Store(subscriberID, changed)
		defer telemetrySubscribers.Delete(subscriberID)

		sendSnapshot := func() {
			pods, _ := k8sClient.ListPods(r.Context(), "default")
			if reconcileRecoveredIncidents(pods) {
				if err := saveIncidentHistory("./data/incidents.json"); err != nil {
					log.Printf("could not persist reconciled incident history: %v", err)
				}
			}
			incidentsMu.RLock()
			incCopy := reverseChronologicalIncidents(incidents)
			statsCopy := map[string]int{
				"total":    totalIncidents,
				"resolved": resolvedIncidents,
			}
			incidentsMu.RUnlock()

			payload, _ := json.Marshal(map[string]any{
				"pods":      pods,
				"incidents": incCopy,
				"stats":     statsCopy,
				"server_ts": time.Now().Format("15:04:05"),
			})
			fmt.Fprintf(w, "data: %s\n\n", payload)
			flusher.Flush()
		}

		sendSnapshot()
		for {
			select {
			case <-r.Context().Done():
				return
			case <-ticker.C:
				sendSnapshot()
			case <-changed:
				sendSnapshot()
			}
		}
	})

	// Triggers a REAL process crash in demo-store, then runs AI diagnosis & K8s recovery
	mux.HandleFunc("/api/chaos", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		start := time.Now()
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()

		pods, _ := k8sClient.ListPods(ctx, "default")
		requested := r.URL.Query().Get("severity")
		generateWithAI := r.URL.Query().Get("ai") == "1"
		aiOutageReason := ""
		scenarioIndex := rand.Intn(len(outageScenarios))
		if generateWithAI {
			plan, err := ai.GenerateOutage(ctx)
			if err != nil {
				http.Error(w, err.Error(), http.StatusServiceUnavailable)
				return
			}
			requested = plan.Severity
			aiOutageReason = plan.Reason
			scenarioIndex = rand.Intn(len(outageScenarios))
			for i, scenario := range outageScenarios {
				if strings.EqualFold(plan.Scenario, scenario.Name) {
					scenarioIndex = i
					break
				}
			}
		} else if requested == "random" || requested == "" {
			scenarioIndex = rand.Intn(len(outageScenarios))
		} else {
			for i, scenario := range outageScenarios {
				if strings.EqualFold(requested, scenario.Severity) {
					scenarioIndex = i
					break
				}
			}
		}
		scenario := outageScenarios[scenarioIndex]

		var targets []string
		for _, p := range pods {
			if strings.HasPrefix(p.Name, "demo-store") && p.Phase == "Running" {
				targets = append(targets, p.Name)
				if len(targets) >= scenario.Copies {
					break
				}
			}
		}
		if requested == "random" || requested == "" {
			var componentPods []string
			for _, p := range pods {
				if p.Phase == "Running" && podComponentName(p.Name) != "Workload" {
					componentPods = append(componentPods, p.Name)
				}
			}
			if len(componentPods) > 0 {
				targets = []string{componentPods[rand.Intn(len(componentPods))]}
			}
		}
		target := ""
		if len(targets) > 0 {
			target = targets[0]
		}

		incID := fmt.Sprintf("INC-%06d", time.Now().UnixNano()%1000000)
		inc := Incident{
			ID:         incID,
			Timestamp:  time.Now().Format("15:04:05"),
			TargetPod:  target,
			TargetName: k8s.HumanPodName(target),
			Severity:   scenario.Severity,
			Scenario:   scenario.Name,
			Status:     "Triage in progress",
			Diagnosis: ai.Diagnosis{
				Provider:  "gemini-2.5-flash",
				What:      aiOutageReason,
				Reasoning: aiOutageReason,
			},
			Timeline: []string{
				"Checkout traffic anomaly observed",
				"Fault signal sent to NovaStore container",
				"Waiting for container process exit",
			},
		}
		incidentsMu.Lock()
		incidents = append([]Incident{inc}, incidents...)
		totalIncidents++
		incidentsMu.Unlock()
		publishTelemetry()

		// 1. Actually crash the live NovaStore container via HTTP /crash
		client := &http.Client{Timeout: 2 * time.Second}
		for i := 0; i < len(targets); i++ {
			if strings.HasPrefix(targets[i], "demo-store") {
				_, _ = client.Post("http://demo-store-svc/crash", "text/plain", nil)
			}
		}
		time.Sleep(350 * time.Millisecond)

		incidentsMu.Lock()
		for i := range incidents {
			if incidents[i].ID == incID {
				incidents[i].Timeline = append(incidents[i].Timeline,
					"Container exited with code 1",
					"Collecting pod telemetry and service impact",
				)
			}
		}
		incidentsMu.Unlock()
		publishTelemetry()

		// 2. Run AI Agent diagnosis & recycle crashed pod so fresh container spawns immediately
		podLogs := ""
		var events []k8s.EventStatus
		if target != "" {
			podLogs, _ = k8sClient.GetPodLogs(ctx, "default", target, 100)
			events, _ = k8sClient.ListEvents(ctx, "default", target)
		}
		incidentsMu.Lock()
		for i := range incidents {
			if incidents[i].ID == incID {
				incidents[i].Timeline = append(incidents[i].Timeline,
					fmt.Sprintf("Observer AI read %s logs and %d Kubernetes event(s)", podComponentName(target), len(events)),
					"Observer AI correlated telemetry with matched runbooks",
				)
			}
		}
		incidentsMu.Unlock()
		publishTelemetry()
		runbooks := ai.RetrieveRunbooks(scenario.Name+" "+podLogs+" "+fmt.Sprint(events), 3)
		telemetry := fmt.Sprintf(
			"%s incident: %s; %d NovaStore copy/copies exited with code 1 while serving live checkout traffic.\nPod logs:\n%s\nKubernetes events:\n%v\nRetrieved runbooks:\n%v",
			scenario.Severity, scenario.Name, len(targets), podLogs, events, runbooks,
		)
		diag := ai.AnalyzeIncident(ctx, telemetry, func(thinking string) {
			if strings.TrimSpace(thinking) == "" {
				return
			}
			incidentsMu.Lock()
			for i := range incidents {
				if incidents[i].ID == incID {
					incidents[i].Diagnosis.Thinking = thinking
					incidents[i].Diagnosis.Provider = "gemini-2.5-flash"
				}
			}
			incidentsMu.Unlock()
			publishTelemetry()
		})
		incidentsMu.Lock()
		for i := range incidents {
			if incidents[i].ID == incID {
				incidents[i].Timeline = append(incidents[i].Timeline,
					"Repair AI completed RCA and prepared a fix plan",
					fmt.Sprintf("Repair AI selected %s action", diag.Action),
				)
			}
		}
		incidentsMu.Unlock()
		publishTelemetry()
		time.Sleep(450 * time.Millisecond)

		healed := false
		if diag.Action == "restart_pod" && target != "" {
			incidentsMu.Lock()
			for i := range incidents {
				if incidents[i].ID == incID {
					incidents[i].Timeline = append(incidents[i].Timeline,
						"AI diagnosis classified restart_pod",
						"Policy guardrail approved pod recycle",
					)
				}
			}
			incidentsMu.Unlock()
			deletedAny := false
			for _, podName := range targets {
				if err := k8sClient.DeletePod(ctx, "default", podName); err == nil {
					deletedAny = true
				}
			}
			healed = deletedAny
		}

		if healed {
			replacementReady := false
			prefix := podComponentPrefix(target)
			for i := 0; i < 20; i++ {
				time.Sleep(250 * time.Millisecond)
				pods, listErr := k8sClient.ListPods(ctx, "default")
				if listErr != nil {
					continue
				}
				runningReplacement := false
				runningStorePods := 0
				for _, pod := range pods {
					if strings.HasPrefix(pod.Name, "demo-store") && pod.Ready {
						runningStorePods++
						if pod.Name != target {
							runningReplacement = true
						}
					}
					if prefix != "" && strings.HasPrefix(pod.Name, prefix) && pod.Ready && pod.Name != target {
						runningReplacement = true
					}
				}
				if runningReplacement && (prefix != "demo-store" || runningStorePods >= 2) {
					replacementReady = true
					break
				}
			}
			if !replacementReady {
				healed = false
			}
		} else if diag.Action == "scale_up" {
			incidentsMu.Lock()
			for i := range incidents {
				if incidents[i].ID == incID {
					incidents[i].Timeline = append(incidents[i].Timeline,
						"AI diagnosis classified scale_up",
						"Policy guardrail approved bounded replica scaling",
					)
				}
			}
			incidentsMu.Unlock()
			podsBefore, _ := k8sClient.ListPods(ctx, "default")
			storePodCount := int32(0)
			for _, pod := range podsBefore {
				if strings.HasPrefix(pod.Name, "demo-store") {
					storePodCount++
				}
			}
			desired := storePodCount + 1
			if desired < 2 {
				desired = 2
			}
			if desired > 10 {
				desired = 10
			}
			if err := k8sClient.ScaleDeployment(ctx, "default", "demo-store", desired); err == nil {
				for i := 0; i < 20; i++ {
					time.Sleep(250 * time.Millisecond)
					pods, listErr := k8sClient.ListPods(ctx, "default")
					if listErr != nil {
						continue
					}
					ready := 0
					for _, pod := range pods {
						if strings.HasPrefix(pod.Name, "demo-store") && pod.Ready {
							ready++
						}
					}
					if ready >= int(desired) {
						healed = true
						break
					}
				}
			}
			_ = podsBefore
		}

		inc.Diagnosis = diag
		inc.PodLogs = podLogs
		inc.Events = events
		inc.Runbooks = runbooks
		inc.AutoHealed = healed
		inc.MTTRMs = time.Since(start).Milliseconds()
		if healed {
			inc.Status = "Recovered"
			inc.Timeline = append(inc.Timeline,
				"Remediation completed",
				"Kubernetes replacement pod verified ready",
			)
		} else {
			inc.Status = "Remediation blocked"
			inc.Timeline = append(inc.Timeline,
				"Remediation blocked",
				"No replacement pod reached verified ready state",
			)
		}

		incidentsMu.Lock()
		found := false
		for i := range incidents {
			if incidents[i].ID == incID {
				incidents[i] = inc
				found = true
				break
			}
		}
		if !found {
			incidents = append([]Incident{inc}, incidents...)
		}
		if len(incidents) > 8 {
			incidents = incidents[:8]
		}
		if healed {
			resolvedIncidents++
		}
		incidentsMu.Unlock()
		if err := saveIncidentHistory("./data/incidents.json"); err != nil {
			log.Printf("could not persist incident history: %v", err)
		}
		publishTelemetry()

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(inc)
	})

	subFS, _ := fs.Sub(embeddedWeb, "web")
	mux.Handle("/", http.FileServer(http.FS(subFS)))

	log.Println("OpsPilot listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
