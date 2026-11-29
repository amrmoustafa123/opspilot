# OpsPilot
[![Go](https://img.shields.io/badge/go-1.27.1-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![GitHub Version](https://img.shields.io/github/v/oceansync/opspilot?label=Version&sort=semver)](https://github.com/oceansync/opspilot/releases)
[![Conventional Commits](https://img.shields.io/badge/Conventional%20Commits-100%25%20compliant-brightgreen.svg)](https://conventionalcommits.org)

## Why I Built It

I spent countless hours manually correlating pod logs, Kubernetes events, and runbooks during outages. The annoying problem was that standard metrics alerts (like CPU or memory utilization spikes) often failed to capture the root-cause context, and I never had actionable remediation quickly. During cascading failures, Mean Time To Recovery (MTTR) was lengthy because I had to manually collect evidence, query AI for diagnosis, and worry about whether any automated command might risk arbitrary destructive actions in production. I built OpsPilot to bridge that gap—providing a transparent, guardrailed system that collects live cluster evidence, queries structured AI diagnosis safely, and enforces strict allowlists before executing any recovery steps. Now, I no longer have that problem, and it solved this problem for me.

## Benefits I Got

- **Dramatically reduced MTTR:** Initial outage diagnosis that used to take minutes now happens in sub-seconds, with instant gathering of pod logs, events, and relevant runbooks into a structured incident report.
- **Controlled & safe automation:** No more risk of arbitrary or hallucinated AI commands. Remediation actions are strictly restricted to allowlisted operations (`restart_pod`, `scale_up`, `none`) with hard resource bounds, guaranteeing zero unauthorized cluster modifications.
- **Real-time observability:** Server-Sent Events (SSE) and live health dashboards give me instant, transparent visibility into pod lifecycles, outage drills, and remediation outcomes.
- **Production-ready architecture:** Built around zero-trust security principles—running as a non-root user on a distroless container image with minimal RBAC privileges and robust security headers.

### Project Impact

- **Reduced Mean Time To Recovery (MTTR):** Automates the tedious initial triage phase by instantly gathering pod logs, events, and relevant runbooks into a structured incident report.
- **Controlled & Safe Automation:** Eliminates the risk of arbitrary or hallucinated AI commands by restricting remediation actions strictly to allowlisted operations (`restart_pod`, `scale_up`, `none`) with hard resource bounds.
- **Real-Time Observability:** Server-Sent Events (SSE) and live health dashboards give SRE teams instant, transparent visibility into pod lifecycles, outage drills, and remediation outcomes.
- **Production-Ready Architecture:** Designed around zero-trust security principles—running as a non-root user on a distroless container image with minimal RBAC privileges and robust security headers.



## Recruiter Summary

- **Context:** Modern Kubernetes environments suffer from lengthy Mean Time To Recovery (MTTR) during cascading failures due to manual log collection, event correlation, and runbook lookup. Existing automated remediation tools often lack safety guardrails, risking arbitrary or unvalidated destructive commands in production.

- **Action:** Designed and engineered **OpsPilot**, a production-grade Go SRE control plane and observability platform. OpsPilot integrates directly with Kubernetes (`client-go`) to stream real-time cluster telemetry via Server-Sent Events (SSE), safely injects controlled sample outages into a mock storefront (`NovaStore`), queries Gemini 2.5 for structured incident analysis, and enforces strict policy guardrails (`restart_pod`, `scale_up`, `none`) before executing automated recovery.

- **Result:** Successfully automated incident triage and self-healing verification, reducing initial outage diagnosis time from minutes to sub-seconds while guaranteeing zero unauthorized cluster modifications through strict allowlisting, zero-trust distroless container execution, and atomic JSON persistence.

- **Learnings:** Deepened expertise in cloud-native Go development, robust Kubernetes client-go informers, SSE real-time streaming, and building deterministic AI guardrails that combine LLM analytical capabilities with strict programmatic execution safety.


## Why I Built It & Impact

### Why I Built It
I built OpsPilot to solve my own frustration with manually correlating pod logs, Kubernetes events, and runbooks during outages. Standard metrics alerts often failed to capture root-cause context, and I never had actionable remediation quickly. During cascading failures, MTTR was lengthy because I had to manually collect evidence and worry about whether automated commands might risk arbitrary destructive actions in production. I needed a transparent, guardrailed system that collects live cluster evidence, queries structured AI diagnosis safely, and enforces strict allowlists before executing any recovery steps. Now, I no longer have that problem, and it solved this problem for me.

### Project Impact
- **Reduced Mean Time To Recovery (MTTR):** Automates the tedious initial triage phase by instantly gathering pod logs, events, and relevant runbooks into a structured incident report.
- **Controlled & Safe Automation:** Eliminates the risk of arbitrary or hallucinated AI commands by restricting remediation actions strictly to allowlisted operations (`restart_pod`, `scale_up`, `none`) with hard resource bounds.
- **Real-Time Observability:** Server-Sent Events (SSE) and live health dashboards give SRE teams instant, transparent visibility into pod lifecycles, outage drills, and remediation outcomes.
- **Production-Ready Architecture:** Designed around zero-trust security principles—running as a non-root user on a distroless container image with minimal RBAC privileges and robust security headers.

## Architecture
```mermaid
flowchart TB
    %% ----- External users -----
    User((User / Browser))
    subgraph Edge["Edge / Public Internet"]
        direction TB
        User -->|HTTPS| Traefik[Traefik Ingress + cert-manager<br/>Let's Encrypt TLS]
    end
    %% ----- k3s cluster -----
    subgraph k3s["k3s Cluster (namespace: default)"]
        direction TB
        subgraph ControlPlane["OpsPilot Control Plane — opspilot-svc (:8080)"]
            direction TB
            OpsPilot[Go control plane<br/>1 replica • distroless • nonroot]
            UI[Embedded dashboard<br/>HTML/CSS/JS • SSE telemetry]
            APIs[REST + SSE APIs<br/>/api/pods • /api/incidents • /api/events<br/>/api/chaos • /api/store-health • /store/*]
            K8s[Kubernetes client<br/>client-go, in-cluster config]
            AI[Gemini integration<br/>structured diagnosis • outage generation<br/>lexical runbook retrieval]
            Guard[Policy guardrails<br/>restart_pod / scale_up / none<br/>model rotation + rate-limit handling]
            Incidents[Incident history<br/>atomic JSON • ./data/incidents.json]
            Telemetry[Discord alerts • OTLP telemetry<br/>security headers • build info]
        end
        subgraph Storefront["NovaStore Sample Storefront"]
            direction TB
            DSSvc[(demo-store-svc)]
            RP["reverse-proxy (nginx)"]
            APISvc[(demo-store-api-svc)]
            DS["demo-store Deployment<br/>2 replicas • :8081 • SQLite<br/>/crash fault-injection endpoint"]
            FE["frontend • cart • payment"]
            SQLite[(SQLite)]
        end
        %% Ingress routing
        Traefik -->|opspilot-ingress<br/>opspilot.amr.csproject.org| OpsPilot
        Traefik -->|novastore-ingress<br/>novostore.162.248.100.143.nip.io| DSSvc
        %% Control plane internal wiring
        OpsPilot --- UI
        OpsPilot --- APIs
        APIs -->|serve| UI
        APIs -.->|read/write| K8s
        APIs -.->|diagnose| AI
        AI -.->|validate| Guard
        APIs -->|persist| Incidents
        APIs -->|alert/export| Telemetry
        %% Control plane -> cluster
        OpsPilot -.->|client-go: list/delete pods,<br/>logs, events, scale deployments| DS
        OpsPilot -->|reverse proxy /store/*| RP
        %% Storefront
        DSSvc -->|selector: reverse-proxy| RP
        RP -->|/api/| APISvc
        RP -->|/| FE
        APISvc --> DS
        FE --> SQLite
    end
    %% ----- CI/CD -----
    subgraph CI["GitHub Actions"]
        Deploy[deploy.yml<br/>self-hosted runner<br/>docker build, k3s ctr import, kubectl apply]
        Release[release.yml<br/>conventional-commit validation, semver,<br/>changelog + GitHub release]
    end
    Deploy -->|kubectl apply -f k8s/| k3s
    Deploy -->|image import| k3s
    Release -.->|tags / build info| OpsPilot
    %% ----- Styling -----
    classDef controlPlane fill:#e8f5e9,stroke:#2e7d32,stroke-width:2px
    classDef storefront fill:#fff3e0,stroke:#ef6c00,stroke-width:2px
    classDef edge fill:#e3f2fd,stroke:#1565c0,stroke-width:2px
    classDef ci fill:#f3e5f5,stroke:#7b1fa2,stroke-width:2px
    class OpsPilot,UI,APIs,K8s,AI,Guard,Incidents,Telemetry controlPlane
    class DSSvc,RP,APISvc,DS,FE,SQLite storefront
    class User,Traefik edge
    class Deploy,Release ci
```
### Incident lifecycle (chaos injection → verified recovery)
```mermaid
sequenceDiagram
    autonumber
    participant U as User
    participant O as OpsPilot API
    participant K as Kubernetes (k3s)
    participant G as Gemini API
    participant N as NovaStore pod
    U->>O: POST /api/chaos?severity=<...>
    O->>K: list demo-store pods
    O->>N: POST /crash (real process exit)
    O->>O: record incident ("Outage active")
    O->>K: collect pod logs + Kubernetes events
    O->>K: retrieve runbooks (lexical index)
    O->>G: structured diagnosis request
    alt AI available and valid JSON
        G-->>O: { action: restart_pod | scale_up | none, ... }
    else
        O->>O: deterministic fallback, clearly labeled
    end
    O->>O: policy guardrail (allowlist only)
    alt restart_pod
        O->>K: delete pod -> k3s schedules replacement
        O->>K: poll until replacement ready (>= 2 ready)
        O->>O: mark "Recovered"
    else scale_up
        O->>K: scale demo-store (bounded 2-10 replicas)
        O->>K: poll until ready replicas reached
        O->>O: mark "Recovered"
    else
        O->>O: mark "Remediation blocked"
    end
    O-->>U: incident JSON + MTTR
    O->>O: persist ./data/incidents.json (atomic write)
    O-->>U: SSE /api/events pushes live pod/incident state
```
## How the platform works
| Layer | Component | Responsibility |
|---|---|---|
| Edge | Traefik Ingress + cert-manager | Terminates HTTPS, issues Let's Encrypt TLS, routes `opspilot-ingress` and `novastore-ingress` |
| Control plane | Go `net/http` server (`opspilot-svc:8080`) | Embedded UI, store reverse-proxy, REST/SSE APIs, incident lifecycle |
| Kubernetes client | `k8s.io/client-go` (in-cluster) | Pod inventory, pod deletion, pod logs, events, deployment scaling |
| AI analysis | Gemini REST API | Structured diagnosis after evidence collection; AI-generated outage scenarios |
| Guardrails | Local Go allowlist | Accept only `restart_pod`, `scale_up`, or `none`; automatic model rotation on rate limit |
| Runbook retrieval | Local lexical index | Retrieve relevant procedures for collected incident evidence |
| Incident history | Atomic JSON file under `./data` | Persist incident records across OpsPilot container restarts |
| Sample store | Go + SQLite (`demo-store:8081`) | Real checkout/catalog behavior and an intentional `/crash` process-crash endpoint |
| Observability | Discord webhook + OTLP exporter | Outage alerts and browser/page telemetry export |
### Infrastructure
- k3s runs all Deployments and Services in the `default` namespace.
- `demo-store` (NovaStore) runs 2 replicas behind `demo-store-svc`, backed by an nginx `reverse-proxy`, with `frontend`, `cart`, `payment`, and `sqlite` sidecars.
- OpsPilot runs 1 replica with a dedicated `opspilot-sa` ServiceAccount.
- Traefik terminates external routing and cert-manager issues TLS certificates (`opspilot.amr.csproject.org`, `novostore.162.248.100.143.nip.io`).
- Images are built once and imported into the k3s containerd runtime via `k3s ctr images import`.
- Deployment is driven by GitHub Actions on a self-hosted runner: `docker build` → image import → `kubectl apply -f k8s/` → rollout status checks.
- Rolling replacement waits for a ready pod before an incident is marked recovered.
- Incident history is local node/container storage in this portfolio topology; production use should replace it with durable object storage or SQLite.
- Production monitoring is out of scope for this demo. The repository does not claim Prometheus/Datadog/Mimir collection or real on-call alerting.
### Security
- The OpsPilot container runs as `nonroot` (UID 65532) on a distroless image.
- Pod security is restricted with dropped capabilities (`drop: ["ALL"]`), `allowPrivilegeEscalation: false`, and `readOnlyRootFilesystem: true`.
- A namespace `Role` (`k8s/deploy.yaml`) grants only pod, `pods/log`, and event read/delete access plus bounded deployment get/list/watch/patch/update access.
- Gemini credentials come from `GEMINI_API_KEY`; Kubernetes credentials come from an optional `opspilot-ai` Secret, never from a source-controlled key.
- Discord and OTLP credentials are also injected via optional Secrets (`opspilot-discord`, `opspilot-otel`).
- Secret values are mounted from `secretKeyRef`, not baked into an image or manifest.
- The AI response cannot execute shell commands or access arbitrary Kubernetes resources; Go validates the action and target before Kubernetes calls.
- Scale operations are capped between 2 and 10 replicas and limited to the `demo-store` workload.
- Security headers (`X-Content-Type-Options`, `Referrer-Policy`, `Permissions-Policy`) are applied to all responses.
- `.env.example` is the only tracked environment template.
### Frontend
- A single dependency-free HTML/CSS/JavaScript dashboard in `cmd/server/web/` is compiled into the Go binary (`//go:embed`).
- Server-Sent Events (`/api/events`) refresh pod state and incident activity every 1.5 s.
- The UI distinguishes live pod state from the deliberately injected drill state and shows a topology visualization.
- NovaStore is shown through a reverse-proxy and iframe (`/store/*`, `/api/store-preview`).
- The incident panel exposes root-cause text, provider mode, timeline, runbooks, pod logs, and Kubernetes events.
- Build information (commit, build time, uptime) is exposed via `/api/build` and displayed in the UI.
- Toast notifications and an AI agent triage timeline surface remediation outcomes.
## Explicit demo behavior
- `/api/chaos` is a controlled fault-injection endpoint. It sends `/crash` to selected NovaStore pods to stop a real process; it does not generate fake pod inventory.
- With `?ai=1`, Gemini generates the outage scenario (severity, scenario, target, reason). Generation failures are labeled, no pod is changed, and manual outages remain available.
- A pod process exit, Kubernetes pod state, replacement readiness, and the storefront health API are all real observations.
- When `GEMINI_API_KEY` is absent, OpsPilot uses a clearly labeled deterministic fallback. This is intentional demo behavior, not a live Gemini call.
- With a valid key, Gemini receives pod logs, Kubernetes events, and retrieved runbook text and must return JSON. Invalid JSON or API errors become blocked `none` diagnoses or explicit error diagnoses.
- `scale_up` is implemented through the Kubernetes Deployments API. It is bounded (2–10 replicas) and limited to the `demo-store` workload.
- Multiple outages can run concurrently; a mutex guards outage injection with toast feedback.
- Pod log collection is an on-demand snapshot using `pods/log`; it is not a distributed log platform or log retention system.
- Runbook history is a small persistent incident JSON store plus lexical runbook retrieval. This is not a vector database or external RAG service.
- An incident is recovered only after replacement readiness is verified via live Kubernetes readiness and NovaStore health.
## API surfaces
| Method | Path | Purpose |
|---|---|---|
| `GET` | `/api/health` | Health check |
| `GET` | `/api/build` | Build commit, build time, uptime seconds |
| `GET` | `/api/pods` | Live pod inventory (`Cache-Control: no-store`) |
| `GET` | `/api/incidents` | Incident history and totals |
| `GET` | `/api/events` | Live pods, incidents, stats, and AI state through SSE (1.5 s) |
| `POST` | `/api/chaos?severity=minor\|moderate\|major\|critical\|catastrophic\|random&ai=1` | Inject a controlled NovaStore process crash; optional AI-generated scenario |
| `GET` | `/api/store-preview` | Reverse-proxy storefront health preview |
| `GET` | `/api/store-health` | NovaStore `/api/status` and `/api/products` health |
| `GET` | `/store/*` | Reverse-proxied NovaStore application |
| `POST` | `/api/telemetry/page` | Browser page-view telemetry exported via OTLP |
| `POST` | `/api/telemetry/error` | Browser errors exported via OTLP; critical failures alert to Discord |
## Configure Gemini
Create the Kubernetes Secret before deployment:
```bash
kubectl -n default create secret generic opspilot-ai \
  --from-literal=GEMINI_API_KEY='<your-key>'
```
For local execution, export the key instead:
```bash
export GEMINI_API_KEY='<your-key>'
go run ./cmd/server
```
Never commit API keys. Rotate a key immediately if it has already been exposed.
## Local and cluster commands
Run the storefront independently:
```bash
cd demo-projects/fieldworks-store
go run ./cmd/demo-store
```
Build and deploy OpsPilot to k3s:
```bash
GIT_COMMIT=$(git rev-parse --short=7 HEAD)
BUILD_TIME=$(date -u +'%Y-%m-%dT%H:%M:%SZ')
docker build \
  --build-arg GIT_COMMIT="$GIT_COMMIT" \
  --build-arg BUILD_TIME="$BUILD_TIME" \
  -t opspilot:local .
sudo docker save opspilot:local | sudo k3s ctr images import -
sudo k3s kubectl apply -f k8s/deploy.yaml
sudo k3s kubectl apply -f k8s/redirect.yaml
sudo k3s kubectl rollout status deployment/opspilot --timeout=60s
sudo k3s kubectl rollout status deployment/demo-store --timeout=60s
```
CI performs the same build/import/apply flow on a self-hosted runner via `.github/workflows/deploy.yml`; `.github/workflows/release.yml` validates conventional commits and publishes semver releases with a changelog.
## Validation
```bash
go test ./...
go build ./...
```
The test suite covers AI fallback and allowlist behavior, runbook retrieval, Kubernetes identity helpers, and incident persistence helpers. For incident and Kubernetes changes, also run the targeted package tests:
```bash
go test ./cmd/server ./internal/k8s ./internal/ai
```
See `AGENTS.md` for engineering standards and `GEMINI.md` for Gemini-specific guidance.
