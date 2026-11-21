package main

import (
	"context"
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"strings"
	"time"

	"opspilot/internal/ai"
	"opspilot/internal/k8s"
)

//go:embed all:web
var embeddedWeb embed.FS

func main() {
	k8sClient, err := k8s.NewInCluster()
	if err != nil {
		log.Fatalf("failed to init k8s client: %v", err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/api/pods", func(w http.ResponseWriter, r *http.Request) {
		pods, err := k8sClient.ListPods(r.Context(), "default")
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(pods)
	})

	mux.HandleFunc("/api/chaos", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", 405)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()

		pods, _ := k8sClient.ListPods(ctx, "default")
		var target string
		for _, p := range pods {
			if strings.HasPrefix(p.Name, "demo-worker") {
				target = p.Name
				break
			}
		}

		diag := ai.AnalyzeIncident(ctx, "Target pod "+target+" reported HTTP 503 spike & 94% memory pressure")
		healed := false
		if diag.Action == "restart_pod" && target != "" {
			if err := k8sClient.DeletePod(ctx, "default", target); err == nil {
				healed = true
			}
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"target_pod":  target,
			"ai_agent":    diag,
			"auto_healed": healed,
		})
	})

	subFS, _ := fs.Sub(embeddedWeb, "web")
	mux.Handle("/", http.FileServer(http.FS(subFS)))

	log.Println("OpsPilot listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
