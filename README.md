# 🛡️ OpsPilot — Autonomous Kubernetes & AI Self-Healing Guardian

**OpsPilot** is a cloud-native site reliability engineering (SRE) control plane written in **Go**. It continuously monitors live Kubernetes (`k3s`) workloads, detects service degradation or pod failures in real time, diagnoses root causes using a **guardrailed AI remediation agent**, and executes safe, deterministic recovery actions before end users are impacted.

> **Live Interactive Demo:** `https://ftp.sh` *(Zero-login sandbox — click "Simulate Service Outage" to watch the Go AI agent detect, diagnose, and heal a failing workload live.)*

---

## 🏗️ System Architecture

```text
[ End User / Recruiter Browser ]
               │  HTTPS (TLS via cert-manager + Let's Encrypt)
               ▼
     [ Traefik Ingress Controller ]
               │
               ▼
┌──────────────────────────────────────────────────────────┐
│  OpsPilot Control Plane (Go 1.26 Distroless Container)    │
│                                                          │
│  ├── Embedded Web UI (//go:embed single-binary static)   │
│  ├── K8s Watcher & Controller (official client-go SDK)   │
│  └── Guardrailed AI SRE Agent                            │
│       ├── Structured JSON Schema Output (Gemini 2.5)     │
│       └── Deterministic Policy Allowlist & Rate Limiter  │
└──────────────┬───────────────────────────┬───────────────┘
               │ In-Cluster RBAC           │ Self-Healing Action
               ▼                           ▼
     [ Kubernetes API Server ]    [ Target Workloads (demo-worker) ]
```

### Why This Architecture Matters
* **Zero-Trust Container Security:** Compiled into a static, non-root `gcr.io/distroless/static-debian12` image (<25 MB) with zero shell access and strict least-privilege Kubernetes `Role`/`RoleBinding` permissions.
* **Deterministic AI Guardrails:** Instead of allowing an LLM arbitrary shell or cluster access, the Go agent enforces strict structured JSON schemas and validates every proposed action against a hard-coded policy allowlist (`restart_pod`, `scale_up`, `none`) before touching the Kubernetes API.
* **Single-Binary Deployment:** Frontend assets are embedded directly into the compiled Go binary using `//go:embed`, simplifying CI/CD and eliminating separate static-file servers.

---

## ✅ What Is Completed (v0.1 — Current Milestone)

* **Cloud Infrastructure & Edge Routing:**
  * Provisioned lightweight Kubernetes (`k3s`) control plane on Linux VPS.
  * Configured **Traefik** Ingress routing with automated **Let's Encrypt** TLS provisioning and renewal via `cert-manager`.
  * Added automated Discord webhook alerting for SSL certificate issuance and expiration monitoring.
* **Go Control Plane & Kubernetes Integration (`internal/k8s`):**
  * Built in-cluster Kubernetes client using `k8s.io/client-go` (`rest.InClusterConfig()`).
  * Implemented real-time pod inventory inspection (`ListPods`) and automated fault remediation (`DeletePod` self-healing recycle).
  * Scoped cluster access via dedicated `ServiceAccount`, `Role`, and `RoleBinding`.
* **AI Incident Diagnosis Engine (`internal/ai`):**
  * Built structured LLM root-cause analysis pipeline targeting Gemini 2.5 Flash (`responseMimeType: application/json`) with a deterministic local fallback for zero-downtime live demos.
  * Implemented action-validation guardrails to block unapproved or destructive remediation commands.
* **Interactive Demo Sandbox (`cmd/server` & `web/`):**
  * Created fault-injection endpoint (`POST /api/chaos`) and live telemetry endpoint (`GET /api/pods`) served alongside an embedded web dashboard.

---

## 🚀 Roadmap & What Is Needed Next

### Phase 1: Real-Time Observability & UI Overhaul *(In Progress)*
* [ ] **Frontend Upgrade:** Rebuild `web/` with **React + TypeScript + Tailwind CSS** featuring a live node/pod topology graph, real-time incident timeline, and latency/CPU sparklines.
* [ ] **Server-Sent Events (SSE) / WebSockets:** Replace 4-second HTTP polling with a Go channel-based SSE broadcaster (`k8s.io/client-go` SharedInformers) for sub-second UI updates when pods terminate and recreate.
* [ ] **Live Gemini API Integration:** Mount `GEMINI_API_KEY` via Kubernetes `Secret` and stream live pod logs (`GetLogs`) + Kubernetes `Events` into the AI prompt context.

### Phase 2: Autoscaling & Persistent Runbook Memory (RAG)
* [ ] **Horizontal Pod Autoscaler (HPA) Integration:** Add `autoscaling/v2` HPA manifests and allow the AI agent to dynamically adjust deployment replica counts (`deployments/scale`) during simulated traffic spikes.
* [ ] **Incident History & Runbook RAG (`pgvector`):** Deploy PostgreSQL with `pgvector` on `k3s` to store past incident embeddings and match incoming failures against historical SRE runbooks.
* [ ] **Discord Incident Reports:** Push rich Discord embeds summarizing root cause, MTTR (Mean Time to Recovery), and action taken after every self-healing event.

### Phase 3: CI/CD Automation
* [ ] **Self-Hosted GitHub Actions Runner:** Configure automated build-and-rollout pipeline on push to `main` (`docker build` -> `k3s ctr images import` -> `kubectl rollout restart`).

---

## 🛠️ Local & Cluster Deployment

## Run the storefront locally

The storefront is a standalone project under
[`demo-projects/fieldworks-store`](demo-projects/fieldworks-store). It has its own
Go module, SQLite database, in-process response cache, REST API, Docker setup,
and embedded frontend.

```bash
cd demo-projects/fieldworks-store
go run ./cmd/demo-store
```

Open `http://localhost:8081`. Data is stored in `./data/store.sqlite`.

### Docker Compose

```bash
cd demo-projects/fieldworks-store
docker compose up --build
```

This starts only the self-contained storefront and a named volume for SQLite.
The service is available at `http://localhost:8081`.

### Configuration

| Variable | Default | Purpose |
|---|---|---|
| `APP_ADDR` | `:8081` | HTTP listen address |
| `DATABASE_PATH` | `./data/store.sqlite` | Persistent SQLite database path |

The existing Kubernetes deployment remains available below for the OpsPilot
control-plane demonstration.

```bash
# 1. Build minimal distroless container image
docker build -t opspilot:local .

# 2. Import image into k3s containerd runtime
sudo docker save opspilot:local | sudo k3s ctr images import -

# 3. Apply RBAC, Workloads, Service, and HTTPS Ingress
sudo k3s kubectl apply -f k8s/
```
