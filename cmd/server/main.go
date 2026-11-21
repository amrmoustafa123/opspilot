package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"opspilot/internal/ai"
	"opspilot/internal/k8s"
)

//go:embed all:web
var embeddedWeb embed.FS

type Incident struct {
	ID         string       `json:"id"`
	Timestamp  string       `json:"timestamp"`
	TargetPod  string       `json:"target_pod"`
	Diagnosis  ai.Diagnosis `json:"diagnosis"`
	AutoHealed bool         `json:"auto_healed"`
	MTTRMs     int64        `json:"mttr_ms"`
}

var (
	incidentsMu sync.RWMutex
	incidents   []Incident
)

func main() {
	k8sClient, err := k8s.NewInCluster()
	if err != nil {
		log.Fatalf("failed to init k8s client: %v", err)
	}

	mux := http.NewServeMux()

	// Real-time Server-Sent Events (SSE) stream pushing cluster + incident state every 1.5s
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

		sendSnapshot := func() {
			pods, _ := k8sClient.ListPods(r.Context(), "default")
			incidentsMu.RLock()
			incCopy := append([]Incident(nil), incidents...)
			incidentsMu.RUnlock()

			payload, _ := json.Marshal(map[string]any{
				"pods":      pods,
				"incidents": incCopy,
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
			}
		}
	})

	mux.HandleFunc("/api/chaos", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		start := time.Now()
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()

		pods, _ := k8sClient.ListPods(ctx, "default")
		var target string
		for _, p := range pods {
			if strings.HasPrefix(p.Name, "demo-worker") && p.Phase == "Running" {
				target = p.Name
				break
			}
		}

		telemetry := fmt.Sprintf("Pod %s reported HTTP 503 spike (42%% error rate) & 94%% container memory pressure", target)
		diag := ai.AnalyzeIncident(ctx, telemetry)

		healed := false
		if diag.Action == "restart_pod" && target != "" {
			if err := k8sClient.DeletePod(ctx, "default", target); err == nil {
				healed = true
			}
		}

		inc := Incident{
			ID:         fmt.Sprintf("INC-%d", time.Now().Unix()%10000),
			Timestamp:  time.Now().Format("15:04:05"),
			TargetPod:  target,
			Diagnosis:  diag,
			AutoHealed: healed,
			MTTRMs:     time.Since(start).Milliseconds(),
		}

		incidentsMu.Lock()
		incidents = append([]Incident{inc}, incidents...)
		if len(incidents) > 10 {
			incidents = incidents[:10]
		}
		incidentsMu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(inc)
	})

	subFS, _ := fs.Sub(embeddedWeb, "web")
	mux.Handle("/", http.FileServer(http.FS(subFS)))

	log.Println("OpsPilot listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
