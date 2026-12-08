<p align="center">
  <img src="assets/logo.svg" alt="OpsPilot logo" width="256" height="256" />
</p>

<h1 align="center">OpsPilot</h1>

<p align="center">
  <strong>Sub-second Kubernetes triage, zero guesswork.</strong><br/>
  Streams live pod logs, cluster events, and runbooks into Gemini AI for instant root-cause diagnosis—then executes strictly allowlisted recovery actions with zero-trust guardrails.
</p>

<p align="center">
  <a href="https://opspilot.amr.csproject.org/">Live Console</a> · <a href="https://amr.csproject.org/">Portfolio</a><br/><br/>
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/go-1.27.1-00ADD8?logo=go&logoColor=white" alt="Go" /></a>
  <a href="https://conventionalcommits.org"><img src="https://img.shields.io/badge/Conventional%20Commits-100%25%20compliant-brightgreen.svg" alt="Conventional Commits" /></a>
  <a href="https://github.com/amrmoustafa123/opspilot/releases/latest">
       <img src="https://img.shields.io/github/v/release/amrmoustafa123/opspilot?color=blue&label=Latest%20Release" alt="Latest Release">
   </a>
  <a href="https://github.com/amrmoustafa123/opspilot/blob/main/LICENSE">
       <img height="21" src="https://img.shields.io/badge/License-MIT-ffffff?labelColor=d4eaf7&color=2e6cc4" alt="license">
   </a>
  <a href="https://github.com/amrmoustafa123/opspilot/actions/workflows/release.yml">
    <img src="https://github.com/amrmoustafa123/opspilot/actions/workflows/release.yml/badge.svg" alt="Release CI">
  </a>
<a href="https://github.com/amrmoustafa123/opspilot/actions/workflows/deploy.yml">
     <img src="https://github.com/amrmoustafa123/opspilot/actions/workflows/deploy.yml/badge.svg" alt="Deploy CI">
  </a>
<a href="https://securityscorecards.dev/viewer/?uri=github.com/amrmoustafa123/opspilot">
 <img src="https://api.securityscorecards.dev/projects/github.com/amrmoustafa123/opspilot/badge" alt="OpenSSF Scorecard">
   </a>

</p>

## Demo

<p align="center">
  <img src="assets/demo/opspilot-dashboard.png" alt="OpsPilot Docker Compose reliability console and NovaStore preview" width="100%" />
</p>

<p align="center">
  <a href="assets/demo/opspilot-demo.mp4">
    <img src="assets/demo/opspilot-demo.gif" alt="Short OpsPilot dashboard walkthrough; open the MP4 video" width="100%" />
  </a><br />
  <a href="assets/demo/opspilot-demo.mp4">Watch the 10-second MP4 walkthrough</a><br />
  <a href="assets/demo/opspilot-outage-walkthrough.mp4">Watch the full six-scenario outage and recovery walkthrough (MP4)</a>
</p>

## Why I Built It

I built OpsPilot because I spent countless hours manually correlating pod logs, Kubernetes events, and runbooks during outages. The frustrating problem was that standard metrics alerts often failed to capture root-cause context, and I never had actionable remediation quickly. During cascading failures, MTTR was lengthy because I had to manually collect evidence and worry about whether automated commands might risk destructive actions in production. I needed a transparent, guardrailed system that collects live cluster evidence, queries AI diagnosis safely, and enforces strict allowlists before executing any recovery steps. Now, I no longer have that problem, and it solved this problem for me.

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



## Summary

- **Context:** Modern Kubernetes environments suffer from lengthy Mean Time To Recovery (MTTR) during cascading failures due to manual log collection, event correlation, and runbook lookup. Existing automated remediation tools often lack safety guardrails, risking arbitrary or unvalidated destructive commands in production.

- **Action:** Designed and engineered **OpsPilot**, a production-grade Go SRE control plane and observability platform. OpsPilot integrates directly with Kubernetes (`client-go`) to stream real-time cluster telemetry via Server-Sent Events (SSE), safely injects controlled sample outages into a mock storefront (`NovaStore`), queries Gemini 2.5 for structured incident analysis, and enforces strict policy guardrails (`restart_pod`, `scale_up`, `none`) before executing automated recovery.

- **Result:** Successfully automated incident triage and self-healing verification, reducing initial outage diagnosis time from minutes to sub-seconds while guaranteeing zero unauthorized cluster modifications through strict allowlisting, zero-trust distroless container execution, and atomic JSON persistence.

- **Learnings:** Deepened expertise in cloud-native Go development, robust Kubernetes client-go informers, SSE real-time streaming, and building deterministic AI guardrails that combine LLM analytical capabilities with strict programmatic execution safety.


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
        Deploy[deploy.yml<br/>GHCR build + approval-gated deploy]
        Release[release.yml<br/>conventional-commit validation, semver,<br/>changelog + GitHub release]
    end
    Deploy -->|approved kubectl apply| k3s
    Deploy -->|commit-tagged image| GHCR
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
    participant K as Kubernetes [k3s]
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
- When installed, Traefik terminates external routing and cert-manager issues TLS certificates for the configured OpsPilot and NovaStore hosts.
- Images are built once, tagged with the commit SHA, and published to GHCR.
- GitHub Actions deploys from a dedicated ARC runner. Runs triggered by `amrmoustafa123` use the `production-auto` environment; other runs require approval in `production`. Both environments must be restricted to `main` and configured with the `KUBECONFIG` secret. The deployer credential can manage Deployments, Services, and ConfigMaps in the `default` namespace, but cannot read Secrets or modify RBAC.
- The ingress manifests require Traefik and cert-manager; they are not installed by the application deployment workflow.
- Rolling replacement waits for a ready pod before an incident is marked recovered.
- Incident history is local node/container storage in this portfolio topology; production use should replace it with durable object storage or SQLite.
- Production monitoring is out of scope for this demo. The repository does not claim Prometheus/Datadog/Mimir collection or real on-call alerting.
- The lightweight Docker Compose runtime uses `docker-compose.yml` and does not require k3s. It monitors the NovaStore HTTP health endpoint and relies on Compose's `restart: always` policy for process recovery; OpsPilot does not mount or access the Docker socket.
### Security
- The OpsPilot container runs as `nonroot` (UID 65532) on a distroless image.
- Pod security is restricted with dropped capabilities (`drop: ["ALL"]`), `allowPrivilegeEscalation: false`, and `readOnlyRootFilesystem: true`.
- A namespace `Role` (`k8s/deploy.yaml`) grants only pod, `pods/log`, and event read/delete access plus bounded deployment get/list/watch/patch/update access.
- The separate deployer Role (`k8s/deployer-rbac.yaml`) is limited to application Deployments, Services, and ConfigMaps in `default`; it cannot read Secrets or modify RBAC.
- The `production` GitHub Environment must be restricted to `main`, require an approval reviewer, and hold the `KUBECONFIG` secret. The `production-auto` environment must also be restricted to `main`, but needs no reviewer; it holds the same `KUBECONFIG` secret for runs triggered by `amrmoustafa123`. The deployment runner disables automatic Kubernetes service-account token mounting.
- Runs by other actors pause in the Actions run for reviewer approval; only then do they receive the `KUBECONFIG` secret. Revoke the deployer service-account token by deleting and recreating `opspilot-deployer-token`, then replace the secret in both environments.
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
- The incident panel exposes root-cause text, provider mode, timeline, and runbooks; pod logs and Kubernetes events are shown only in Kubernetes mode.
- Build information (commit, build time, uptime) is exposed via `/api/build` and displayed in the UI.
- Toast notifications and an AI agent triage timeline surface remediation outcomes.
## Explicit demo behavior
- `/api/chaos` is a controlled fault-injection endpoint. It sends `/crash` to the live NovaStore process; runtime inventory comes from Kubernetes when in-cluster, or from the configured store health endpoint in Docker Compose mode.
- With `?ai=1`, Gemini generates the outage scenario (severity, scenario, target, reason). Generation failures are labeled, no pod is changed, and manual outages remain available.
- Kubernetes mode uses live pod state and replacement readiness. Docker Compose mode reports live store health and verifies both store health endpoints after Compose restarts the crashed process.
- When `GEMINI_API_KEY` is absent, OpsPilot uses a clearly labeled deterministic fallback. This is intentional demo behavior, not a live Gemini call.
- With a valid key, Kubernetes mode supplies pod logs and events; Docker Compose mode does not expose Docker logs or events to OpsPilot. Both modes include retrieved runbook context and require structured JSON. Invalid JSON or API errors become blocked `none` diagnoses or explicit error diagnoses.
- `scale_up` is available only in Kubernetes mode, bounded (2–10 replicas) and limited to `demo-store`. Docker Compose mode does not access the Docker Engine API or scale containers.
- Multiple outages can run concurrently; a mutex guards outage injection with toast feedback.
- Kubernetes pod log collection is an on-demand snapshot using `pods/log`; Docker Compose log access remains with the operator and is not exposed to OpsPilot.
- Runbook history is a small persistent incident JSON store plus lexical runbook retrieval. This is not a vector database or external RAG service.
- Recovery is reported only after the active runtime's health checks pass: replacement pod readiness in Kubernetes or both NovaStore health endpoints in Docker Compose.
## API surfaces
| Method | Path | Purpose |
|---|---|---|
| `GET` | `/api/health` | Health check |
| `GET` | `/api/build` | Build commit, build time, uptime seconds |
| `GET` | `/api/pods` | Runtime-aware workload inventory/health (`Cache-Control: no-store`) |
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
Run the lightweight Docker Compose dashboard and storefront without k3s:
```bash
docker compose up -d --build
docker compose logs -f opspilot demo-store
```
The Compose runtime monitors the store's HTTP health endpoints and uses
`restart: always` for a crashed store process. OpsPilot does not mount
`/var/run/docker.sock`; Docker Engine logs and replica scaling remain operator
tasks.

Run the storefront independently:
```bash
cd demo-projects/fieldworks-store
go run ./cmd/demo-store
```
One-time cluster bootstrap (run with a cluster-admin kubeconfig):
```bash
kubectl apply -f rbac.yaml
kubectl apply -f k8s/deployer-rbac.yaml
```
Reapply `k8s/deployer-rbac.yaml` with a cluster-admin kubeconfig whenever its permissions change. Before applying application manifests, the deploy workflow checks that the deployer can list and watch Deployments in `default`; it stops with an actionable error if cluster RBAC is stale.
Create a `production` GitHub Environment restricted to `main`, require a reviewer, and add a `KUBECONFIG` environment secret for the `opspilot-deployer` ServiceAccount. Pushes to `main` build commit-tagged images in GHCR; the deploy job pauses for approval before using that credential. The deployer Role is namespaced and cannot read Secrets or alter RBAC. `.github/workflows/release.yml` validates conventional commits and publishes semver releases with a changelog.

### Branch PRs and MergeCheck

`.github/workflows/auto-pr.yml` opens a PR to `main` for non-main branch pushes by `amrmoustafa123`. Add a repository Actions secret named `PR_CREATION_TOKEN` containing a fine-grained PAT for this repository with **Contents: read** and **Pull requests: read and write**. Using this PAT allows the PR's normal GitHub Actions workflows to run.

Install the MergeCheck GitHub App on this repository with its documented permissions (pull requests read/write, commit statuses read/write, contents read, metadata read) and subscribe it to pull-request events. MergeCheck then receives the PR webhook, runs its isolated test and scan pipeline, and posts or updates its result comment and commit status. `.mergecheck.yml` configures the sandbox to run `go test ./...` with Go 1.27.1. MergeCheck reads this config from the PR's base branch, so merge the config to `main` before expecting it to apply to later PRs. The service's default Go test image is also Go 1.27.1, so the bootstrap PR is compatible before its repo config is on `main`.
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
