package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"sync/atomic"
	"time"
)

var ordersProcessed atomic.Uint64

func main() {
	hostname, _ := os.Hostname()
	startTime := time.Now()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		count := ordersProcessed.Add(1)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `
		<div style="font-family:system-ui;background:#090d16;color:#e2e8f0;padding:16px;border-radius:8px;border:1px solid #1e293b;">
			<div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:8px;">
				<strong style="color:#38bdf8;">🛒 NovaStore Checkout API (Live App)</strong>
				<span style="background:#064e3b;color:#34d399;padding:2px 8px;border-radius:99px;font-size:12px;font-weight:700;">● ONLINE</span>
			</div>
			<div style="font-size:13px;color:#94a3b8;line-height:1.6;">
				<div>Served by Container: <code style="color:#f8fafc;background:#1e293b;padding:2px 6px;border-radius:4px;">%s</code></div>
				<div>Container Uptime: <strong>%s</strong> | Live Requests Served: <strong>#%d</strong></div>
			</div>
		</div>`, hostname, time.Since(startTime).Round(time.Second), count)
	})

	// Real crash endpoint: terminates the container process immediately
	http.HandleFunc("/crash", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("CRITICAL: Simulated memory corruption / fatal panic on %s! Exiting process...", hostname)
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("FATAL: Container process crashed (exit code 1)"))
		go func() {
			time.Sleep(150 * time.Millisecond)
			os.Exit(1)
		}()
	})

	log.Printf("NovaStore worker %s listening on :8081", hostname)
	log.Fatal(http.ListenAndServe(":8081", nil))
}
