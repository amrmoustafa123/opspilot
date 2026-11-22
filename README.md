# OpsPilot

OpsPilot is a portfolio-grade SRE and Kubernetes operations platform. It is not
presented as an AI that automatically fixes an arbitrary cluster. It is a Go
control plane for observing workloads, injecting controlled sample failures,
correlating Kubernetes evidence, requesting structured Gemini analysis, applying
only allowlisted actions, and recording incident outcomes.

The live demo has a clear purpose: demonstrate Kubernetes recovery behavior and
an SRE workflow on two replicas of a sample storefront.

## How the platform works

```text
Browser
  |
  | HTTPS
  v
Traefik Ingress + cert-manager
  |
  v
OpsPilot Go control plane (:8080)
  |-- pod inventory, logs, and events through client-go
  |-- structured Gemini 2.5 Flash diagnosis
  |-- lexical runbook retrieval
  |-- restart_pod / scale_up / none policy guardrail
  |-- SSE telemetry and JSON incident history
  |
  v
demo-store Deployment (NovaStore, 2 replicas)
  |
  v
SQLite-backed storefront (:8081)
```

### Backend

| Component | Implementation | Responsibility |
|---|---|---|
| Control server | Go `net/http` | Embedded UI, store proxy, REST/SSE APIs, incident lifecycle |
| Kubernetes client | `k8s.io/client-go` | In-cluster inventory, pod deletion, pod logs, events, deployment scaling |
| AI analysis | Gemini REST API | Structured diagnosis after evidence collection |
| Guardrails | Local Go allowlist | Accept only `restart_pod`, `scale_up`, or `none` |
| Runbook retrieval | Local lexical index | Retrieve relevant procedures for the collected incident evidence |
| Incident history | Atomic JSON file under `./data` | Persist incident records across OpsPilot container restarts |
| Sample store | Go + SQLite | Real checkout/catalog behavior and an intentional process-crash endpoint |

### Infrastructure

- k3s runs both Deployments and their Services.
- NovaStore uses two replicas behind `demo-store-svc`.
- OpsPilot uses one replica with a dedicated ServiceAccount.
- Traefik terminates external routing and cert-manager issues TLS certificates.
- External addresses and hostnames are deployment-specific and documented in
  `k8s/redirect.yaml`.
- Images are built once and imported into the k3s containerd runtime.

### Security

- The OpsPilot container runs as `nonroot` and uses a distroless image.
- Kubernetes pod security is restricted with dropped capabilities,
  `allowPrivilegeEscalation: false`, and `readOnlyRootFilesystem: true`.
- A namespace `Role` grants only pod and event read/delete access plus bounded
  deployment get/list/watch/update access.
- Gemini credentials come from `GEMINI_API_KEY`; Kubernetes credentials come
  from an optional `opspilot-ai` Secret, never from a source-controlled key.
- The secret value is mounted as an environment variable from
  `secretKeyRef`, not baked into an image or manifest.
- The AI response cannot execute shell commands or access arbitrary Kubernetes
  resources; Go validates the action and target before Kubernetes calls.
- Scale operations are capped between 2 and 5 replicas.
- `.env.example` is the only tracked environment template.

### Frontend

- A single HTML/CSS/JavaScript dashboard in `cmd/server/web/` is compiled into the Go binary.
- Server-Sent Events refresh pod state and incident activity every 500 ms.
- The UI distinguishes live pod state from the deliberately injected drill state.
- NovaStore is shown through a reverse-proxy and iframe.
- The incident panel exposes root-cause text, provider mode, timeline, runbooks,
  pod logs, and Kubernetes events.

### Deployment concerns

- The GitHub Actions workflow is intended for a self-hosted runner that can access
  Docker, k3s, and containerd on the target host.
- Deployment is a local image import plus `kubectl apply` and rollout status checks.
- Rolling replacement waits for a ready pod before an incident is marked recovered.
- Incident history is local node/container storage in this portfolio topology;
  production use should replace it with durable object storage or PostgreSQL.
- Production monitoring is out of scope for this demo. The repository does not
  claim Prometheus/Datadog/Mimir collection or real on-call alerting.

## Explicit demo behavior

- `/api/chaos` is a controlled fault-injection endpoint. It sends `/crash` to
  selected NovaStore pods to stop a real process; it does not generate fake pod
  inventory.
- A pod process exit, Kubernetes pod state, replacement readiness, and the
  storefront health API are all real observations.
- When `GEMINI_API_KEY` is absent, OpsPilot uses a clearly labeled deterministic
  fallback. This is intentional demo behavior, not a live Gemini call.
- With a valid key, Gemini receives pod logs, Kubernetes events, and retrieved
  runbook text and must return JSON. Invalid JSON or API errors become blocked
  `none` diagnoses or explicit error diagnoses.
- `scale_up` is implemented through the Kubernetes Deployments API. It is bounded
  and limited to the `demo-store` workload.
- Pod log collection is an on-demand snapshot using `pods/log`; it is not a
  distributed log platform or log retention system.
- Runbook history is a small persistent incident JSON store plus lexical
  runbook retrieval. This is not a vector database or external RAG service.

## API surfaces

| Method | Path | Purpose |
|---|---|---|
| `GET` | `/api/events` | Live pods, incidents, and totals through SSE |
| `POST` | `/api/chaos?severity=minor\|moderate\|major\|critical\|catastrophic\|random` | Inject a controlled NovaStore process crash |
| `GET` | `/api/store-preview` | Reverse-proxy storefront health preview |
| `GET` | `/store/*` | Reverse-proxied NovaStore application |
| `GET` | `/api/incidents` | Incident history endpoint |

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

Build and deploy OpsPilot:

```bash
GIT_COMMIT=$(git rev-parse --short=7 HEAD)
BUILD_TIME=$(date -u +'%Y-%m-%dT%H:%M:%SZ')
docker build \
  --build-arg GIT_COMMIT="$GIT_COMMIT" \
  --build-arg BUILD_TIME="$BUILD_TIME" \
  -t opspilot:local .
sudo docker save opspilot:local | sudo k3s ctr images import -
sudo k3s kubectl apply -f k8s/
sudo k3s kubectl rollout status deployment/opspilot --timeout=60s
sudo k3s kubectl rollout status deployment/demo-store --timeout=60s
```

## Validation

```bash
go test ./...
go build ./...
```

The test suite covers AI fallback and allowlist behavior, runbook retrieval,
Kubernetes identity helpers, and incident persistence helpers.
