package main

import (
	"bytes"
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
	buildCommit          = "unknown"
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

func isCriticalSystemFailure(attributes map[string]any) bool {
	text := strings.ToLower(fmt.Sprint(attributes))
	for _, marker := range []string{
		"disk pressure", "disk full", "out of disk",
		"out of memory", "oomkilled", "oom killed",
		"crashloopbackoff", "liveness probe failed",
		"readiness probe failed", "container cannot start",
		"node not ready", "panic:",
	} {
		if strings.Contains(text, marker) {
			return true
		}
	}
	return false
}

func sendDiscordAlert(title, description string) {
	webhook := strings.TrimSpace(os.Getenv("DISCORD_WEBHOOK_URL"))
	if webhook == "" {
		return
	}
	payload, err := json.Marshal(map[string]any{
		"content": "<@324920582665928727> OpsPilot outage alert",
		"embeds": []map[string]any{{
			"title":       title,
			"description": description,
			"color":       15158332,
			"timestamp":   time.Now().UTC().Format(time.RFC3339),
		}},
	})
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhook, bytes.NewReader(payload))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("could not send Discord outage alert: %v", err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Printf("Discord outage alert returned HTTP %d", resp.StatusCode)
	}
}

func sendOTLPLog(eventName string, attributes map[string]any) {
	endpoint := strings.TrimRight(strings.TrimSpace(os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")), "/")
	if endpoint == "" {
		return
	}
	resourceAttributes := []map[string]any{
		{"key": "service.name", "value": map[string]any{"stringValue": "opspilot"}},
		{"key": "deployment.environment", "value": map[string]any{"stringValue": "kubernetes"}},
	}
	otelAttributes := make([]map[string]any, 0, len(attributes)+1)
	otelAttributes = append(otelAttributes, map[string]any{
		"key": "event.name", "value": map[string]any{"stringValue": eventName},
	})
	for key, value := range attributes {
		switch typed := value.(type) {
		case string:
			otelAttributes = append(otelAttributes, map[string]any{"key": key, "value": map[string]any{"stringValue": typed}})
		case bool:
			otelAttributes = append(otelAttributes, map[string]any{"key": key, "value": map[string]any{"boolValue": typed}})
		case int:
			otelAttributes = append(otelAttributes, map[string]any{"key": key, "value": map[string]any{"intValue": fmt.Sprintf("%d", typed)}})
		case int64:
			otelAttributes = append(otelAttributes, map[string]any{"key": key, "value": map[string]any{"intValue": fmt.Sprintf("%d", typed)}})
		default:
			otelAttributes = append(otelAttributes, map[string]any{"key": key, "value": map[string]any{"stringValue": fmt.Sprint(typed)}})
		}
	}
	payload, err := json.Marshal(map[string]any{
		"resourceLogs": []map[string]any{{
			"resource": map[string]any{"attributes": resourceAttributes},
			"scopeLogs": []map[string]any{{
				"scope": map[string]any{"name": "opspilot.web"},
				"logRecords": []map[string]any{{
					"timeUnixNano": fmt.Sprintf("%d", time.Now().UnixNano()),
					"severityText": "INFO",
					"body":         map[string]any{"stringValue": eventName},
					"attributes":   otelAttributes,
				}},
			}},
		}},
	})
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	url := endpoint
	if !strings.HasSuffix(url, "/v1/logs") {
		url += "/v1/logs"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	if header := strings.TrimSpace(os.Getenv("OTEL_EXPORTER_OTLP_HEADERS")); header != "" {
		for _, pair := range strings.Split(header, ",") {
			name, value, ok := strings.Cut(pair, "=")
			if ok {
				req.Header.Set(strings.TrimSpace(name), strings.TrimSpace(value))
			}
		}
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("could not export OTLP telemetry: %v", err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Printf("OTLP telemetry export returned HTTP %d", resp.StatusCode)
	}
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
	case strings.HasPrefix(name, "sqlite"):
		return "SQLite"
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
	case "SQLite":
		return "sqlite"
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
		generationFailed := stored[i].Diagnosis.Action == "none" ||
			strings.Contains(strings.ToLower(stored[i].Scenario), "generation failed")
		if generationFailed {
			stored[i].AutoHealed = false
			stored[i].Status = "Remediation blocked"
		} else if stored[i].AutoHealed {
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

func reconcileRecoveredIncidents(pods []k8s.PodStatus, minimumReadyStoreCopies int) bool {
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
		generationFailed := incident.Diagnosis.Action == "none" ||
			strings.Contains(strings.ToLower(incident.Scenario), "generation failed")
		if generationFailed {
			if incident.AutoHealed || strings.EqualFold(incident.Status, "Recovered") {
				incident.AutoHealed = false
				incident.Status = "Remediation blocked"
				filtered := incident.Timeline[:0]
				for _, step := range incident.Timeline {
					if step != "Live NovaStore service verified healthy" &&
						step != "Incident history reconciled after verified recovery" {
						filtered = append(filtered, step)
					}
				}
				incident.Timeline = filtered
				changed = true
			}
			continue
		}
		if incident.AutoHealed || strings.EqualFold(incident.Status, "Recovered") {
			continue
		}
		status := strings.ToLower(strings.TrimSpace(incident.Status))
		if status == "outage active" ||
			status == "gemini triaging" ||
			status == "recovery in progress" ||
			status == "triage in progress" {
			continue
		}
		prefix := podComponentPrefix(incident.TargetPod)
		if prefix == "demo-store" && readyStorePods < minimumReadyStoreCopies {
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
	resolvedIncidents = 0
	for i := range incidents {
		if incidents[i].AutoHealed {
			resolvedIncidents++
		}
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

func withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy",
			"attribution-reporting=(), browsing-topics=(), join-ad-interest-group=(), "+
				"run-ad-auction=(), private-aggregation=(), interest-cohort=()")
		next.ServeHTTP(w, r)
	})
}

func storeBaseURL() string {
	if v := strings.TrimRight(strings.TrimSpace(os.Getenv("STORE_URL")), "/"); v != "" {
		return v
	}
	return "http://demo-store-svc"
}

func storeHealthy(ctx context.Context) bool {
	client := &http.Client{Timeout: 750 * time.Millisecond}
	for _, path := range []string{"/api/status", "/api/products"} {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, storeBaseURL()+path, nil)
		if err != nil {
			return false
		}
		resp, err := client.Do(req)
		if err != nil {
			return false
		}
		_ = resp.Body.Close()
		if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
			return false
		}
	}
	return true
}

func waitForStoreRecovery(ctx context.Context) bool {
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		if storeHealthy(ctx) {
			return true
		}
		select {
		case <-ctx.Done():
			return false
		case <-ticker.C:
		}
	}
}

func main() {
	loadIncidentHistory("./data/incidents.json")
	var k8sClient *k8s.Client
	if os.Getenv("RUNTIME_MODE") == "docker-compose" {
		k8sClient = k8s.NewDockerCompose(storeBaseURL())
		log.Printf("using Docker Compose service health and restart policy; Docker Engine access is not enabled")
	} else {
		var err error
		k8sClient, err = k8s.NewInCluster()
		if err != nil {
			log.Printf("warning: k8s in-cluster config unavailable (%v); monitoring the configured store URL", err)
			k8sClient = k8s.NewDockerCompose(storeBaseURL())
		}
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
	mux.HandleFunc("/api/telemetry/page", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		var payload struct {
			Path      string `json:"path"`
			Language  string `json:"language"`
			Platform  string `json:"platform"`
			UserAgent string `json:"user_agent"`
			Timezone  string `json:"timezone"`
			Width     int    `json:"width"`
			Height    int    `json:"height"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&payload); err != nil {
			http.Error(w, "invalid telemetry payload", http.StatusBadRequest)
			return
		}
		clientIP := strings.TrimSpace(r.Header.Get("CF-Connecting-IP"))
		if clientIP == "" {
			clientIP = strings.TrimSpace(r.Header.Get("X-Forwarded-For"))
			if comma := strings.Index(clientIP, ","); comma >= 0 {
				clientIP = strings.TrimSpace(clientIP[:comma])
			}
		}
		if clientIP == "" {
			clientIP = r.RemoteAddr
		}
		country := strings.TrimSpace(r.Header.Get("CF-IPCountry"))
		if country == "" {
			country = strings.TrimSpace(r.Header.Get("X-Country-Code"))
		}
		region := strings.TrimSpace(r.Header.Get("X-Region"))
		city := strings.TrimSpace(r.Header.Get("X-City"))
		sendOTLPLog("page_view", map[string]any{
			"client.address":          clientIP,
			"client.country":          country,
			"client.region":           region,
			"client.city":             city,
			"url.path":                payload.Path,
			"user_agent.original":     payload.UserAgent,
			"os.name":                 payload.Platform,
			"browser.language":        payload.Language,
			"browser.timezone":        payload.Timezone,
			"browser.viewport_width":  payload.Width,
			"browser.viewport_height": payload.Height,
		})
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/api/telemetry/error", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		var payload map[string]any
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&payload); err != nil {
			http.Error(w, "invalid telemetry payload", http.StatusBadRequest)
			return
		}
		sendOTLPLog("browser_error", payload)
		if isCriticalSystemFailure(payload) {
			message, _ := json.Marshal(payload)
			sendDiscordAlert("OpsPilot: critical system failure", fmt.Sprintf("A critical system failure was reported.\n\n```json\n%s\n```", message))
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/api/incidents", func(w http.ResponseWriter, r *http.Request) {
		pods, _ := k8sClient.ListPods(r.Context(), "default")
		if reconcileRecoveredIncidents(pods, k8sClient.MinimumReadyStoreCopies()) {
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

	mux.HandleFunc("/api/pods", func(w http.ResponseWriter, r *http.Request) {
		pods, err := k8sClient.ListPods(r.Context(), "default")
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"pods": pods, "runtime": k8sClient.RuntimeName(), "server_ts": time.Now().Format("15:04:05"),
		})
	})

	storeURL, _ := url.Parse(storeBaseURL() + "/")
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
		resp, err := client.Get(storeBaseURL() + "/")
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`<div style="font-family:system-ui;background:#450a0a;color:#fecaca;padding:16px;border-radius:8px;border:1px solid #991b1b;"><strong>503 SERVICE UNAVAILABLE:</strong> NovaStore is unavailable while its configured runtime recovers the service.</div>`))
			return
		}
		defer resp.Body.Close()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.Copy(w, resp.Body)
	})

	mux.HandleFunc("/api/store-health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		client := &http.Client{Timeout: 1500 * time.Millisecond}

		statusResp, statusErr := client.Get(storeBaseURL() + "/api/status")
		productsResp, productsErr := client.Get(storeBaseURL() + "/api/products")
		statusHealthy := statusErr == nil
		productsHealthy := productsErr == nil
		if statusResp != nil {
			defer statusResp.Body.Close()
			statusHealthy = statusResp.StatusCode >= 200 && statusResp.StatusCode < 300
		}
		if productsResp != nil {
			defer productsResp.Body.Close()
			productsHealthy = productsResp.StatusCode >= 200 && productsResp.StatusCode < 300
		}
		healthy := statusHealthy && productsHealthy

		_ = json.NewEncoder(w).Encode(map[string]any{
			"healthy":     healthy,
			"status_ok":   statusHealthy,
			"products_ok": productsHealthy,
			"server_ts":   time.Now().Format("15:04:05"),
		})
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
			if reconcileRecoveredIncidents(pods, k8sClient.MinimumReadyStoreCopies()) {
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

			aiDisabled, aiReason := ai.IsAIDisabled()
			payload, _ := json.Marshal(map[string]any{
				"pods":          pods,
				"runtime":       k8sClient.RuntimeName(),
				"incidents":     incCopy,
				"stats":         statsCopy,
				"server_ts":     time.Now().Format("15:04:05"),
				"ai_disabled":   aiDisabled,
				"ai_reason":     aiReason,
				"current_model": ai.CurrentGeminiModel(),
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
				failure := err.Error()
				isRateLimitExhausted := strings.Contains(strings.ToLower(failure), "rate limit") ||
					strings.Contains(strings.ToLower(failure), "temporarily disabled")
				rootCause := "Gemini could not generate a permitted outage plan."
				fixMsg := "No remediation was needed; retry after the Gemini outage-generation error is resolved."
				if isRateLimitExhausted {
					rootCause = "AI features temporarily disabled due to rate limits across all models."
					fixMsg = "AI features will re-enable automatically once rate limits reset. In the meantime, manual outages remain available."
				}
				incID := fmt.Sprintf("INC-%06d", time.Now().UnixNano()%1000000)
				failedIncident := Incident{
					ID:         incID,
					Timestamp:  time.Now().Format("15:04:05"),
					TargetName: "NovaStore",
					Severity:   "Outage",
					Scenario:   "AI outage generation failed",
					Status:     "Remediation blocked",
					Diagnosis: ai.Diagnosis{
						RootCause: rootCause,
						Action:    "none",
						Reasoning: failure,
						Provider:  "gemini-error",
						What:      "The random AI-induced outage was not injected.",
						Broke:     "No NovaStore pod was changed because outage generation failed.",
						Fix:       fixMsg,
					},
					Timeline: []string{
						"Gemini outage-generation request started",
						"Gemini outage-generation request failed",
						failure,
					},
				}
				incidentsMu.Lock()
				incidents = append([]Incident{failedIncident}, incidents...)
				totalIncidents++
				if len(incidents) > 8 {
					incidents = incidents[:8]
				}
				incidentsMu.Unlock()
				publishTelemetry()
				if err := saveIncidentHistory("./data/incidents.json"); err != nil {
					log.Printf("could not persist AI outage generation failure: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusServiceUnavailable)
				_ = json.NewEncoder(w).Encode(map[string]any{"error": failure, "ai_disabled": isRateLimitExhausted})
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
				if p.Phase == "Running" &&
					(k8sClient.IsDockerCompose() && strings.HasPrefix(p.Name, "demo-store") ||
						!k8sClient.IsDockerCompose() && podComponentName(p.Name) != "Workload") {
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
		targetName := k8s.HumanPodName(target)
		if k8sClient.IsDockerCompose() && target != "" {
			targetName = "NovaStore"
		}
		inc := Incident{
			ID:         incID,
			Timestamp:  time.Now().Format("15:04:05"),
			TargetPod:  target,
			TargetName: targetName,
			Severity:   scenario.Severity,
			Scenario:   scenario.Name,
			Status:     "Outage active",
			Diagnosis: ai.Diagnosis{
				Provider:  ai.CurrentGeminiModel(),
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
		faultInjected := false
		for i := 0; i < len(targets); i++ {
			if strings.HasPrefix(targets[i], "demo-store") {
				resp, err := client.Post(storeBaseURL()+"/crash", "text/plain", nil)
				if err == nil {
					faultInjected = faultInjected || resp.StatusCode == http.StatusServiceUnavailable
					_ = resp.Body.Close()
				}
			}
		}
		time.Sleep(350 * time.Millisecond)

		incidentsMu.Lock()
		for i := range incidents {
			if incidents[i].ID == incID {
				if faultInjected {
					incidents[i].Timeline = append(incidents[i].Timeline,
						"Container exited with code 1",
						"Collecting workload telemetry and service impact",
					)
				} else {
					incidents[i].Timeline = append(incidents[i].Timeline,
						"Outage signal was not accepted by the NovaStore service",
					)
				}
				incidents[i].Status = "Gemini triaging"
			}
		}
		incidentsMu.Unlock()
		publishTelemetry()

		// 2. Run AI diagnosis and collect runtime-specific evidence.
		podLogs := ""
		var events []k8s.EventStatus
		if target != "" && !k8sClient.IsDockerCompose() {
			podLogs, _ = k8sClient.GetPodLogs(ctx, "default", target, 100)
			events, _ = k8sClient.ListEvents(ctx, "default", target)
		}
		incidentsMu.Lock()
		for i := range incidents {
			if incidents[i].ID == incID {
				if k8sClient.IsDockerCompose() {
					incidents[i].Timeline = append(incidents[i].Timeline,
						"Observer AI checked Docker Compose service health",
						"Observer AI correlated the fault with the configured container restart policy",
					)
				} else {
					incidents[i].Timeline = append(incidents[i].Timeline,
						fmt.Sprintf("Observer AI read %s logs and %d Kubernetes event(s)", podComponentName(target), len(events)),
						"Observer AI correlated telemetry with matched runbooks",
					)
				}
			}
		}
		incidentsMu.Unlock()
		publishTelemetry()
		runbooks := ai.RetrieveRunbooks(scenario.Name+" "+podLogs+" "+fmt.Sprint(events), 3)
		telemetry := fmt.Sprintf(
			"%s incident: %s; %d NovaStore container(s) exited with code 1 while serving live checkout traffic.\nContainer logs:\n%s\nRuntime events:\n%v\nRetrieved runbooks:\n%v",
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
					incidents[i].Diagnosis.Provider = ai.CurrentGeminiModel()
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
				if diag.Action == "restart_pod" || diag.Action == "scale_up" {
					incidents[i].Status = "Recovery in progress"
				} else {
					incidents[i].Status = "Remediation blocked"
				}
			}
		}
		incidentsMu.Unlock()
		publishTelemetry()
		time.Sleep(450 * time.Millisecond)

		healed := false
		if k8sClient.IsDockerCompose() {
			incidentsMu.Lock()
			for i := range incidents {
				if incidents[i].ID == incID {
					incidents[i].Timeline = append(incidents[i].Timeline,
						"Docker Compose restart policy handles the crashed store container",
					)
					if diag.Action == "scale_up" {
						incidents[i].Timeline = append(incidents[i].Timeline,
							"Replica scaling is unavailable without Docker Engine access",
						)
					}
				}
			}
			incidentsMu.Unlock()
			healed = faultInjected && waitForStoreRecovery(ctx)
		} else if diag.Action == "restart_pod" && target != "" {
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

		if healed && !k8sClient.IsDockerCompose() {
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
		} else if !k8sClient.IsDockerCompose() && diag.Action == "scale_up" {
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

		if diag.Thinking == "" {
			incidentsMu.RLock()
			for _, item := range incidents {
				if item.ID == incID && item.Diagnosis.Thinking != "" {
					diag.Thinking = item.Diagnosis.Thinking
					break
				}
			}
			incidentsMu.RUnlock()
		}
		inc.Diagnosis = diag
		inc.PodLogs = podLogs
		inc.Events = events
		inc.Runbooks = runbooks
		inc.AutoHealed = healed
		inc.MTTRMs = time.Since(start).Milliseconds()
		if healed {
			inc.Status = "Recovered"
			if k8sClient.IsDockerCompose() {
				inc.Timeline = append(inc.Timeline,
					"Docker Compose restarted the store container",
					"NovaStore health endpoint verified healthy",
				)
			} else {
				inc.Timeline = append(inc.Timeline,
					"Remediation completed",
					"Kubernetes replacement pod verified ready",
				)
			}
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
	log.Fatal(http.ListenAndServe(":8080", withSecurityHeaders(mux)))
}
