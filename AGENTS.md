# Repository Agent Instructions

## Scope

These instructions apply to the entire OpsPilot repository. Read this file and
`GEMINI.md` before changing code.

## Project purpose

OpsPilot is a Go control plane that observes Kubernetes workloads, injects
controlled NovaStore failures, correlates Kubernetes and runbook evidence,
requests a structured Gemini diagnosis, and applies only allowlisted recovery
actions. Preserve that distinction between real observations and demo actions.

Do not claim that a synthetic outage, fallback response, or API-generation failure
is a real incident or recovery.

## Engineering standards

- Use Go idioms and keep changes small and specific.
- Prefer the standard library and existing packages; do not add dependencies
  without a clear need.
- Preserve type safety. Do not use `interface{}` or `as any`-equivalent casts to
  bypass validation.
- Keep Kubernetes operations guarded. Supported AI actions are only
  `restart_pod`, `scale_up`, and `none`.
- Scale NovaStore between 2 and 5 replicas. Never expand the scope of automatic
  Kubernetes mutation beyond the intended bounded workload.
- Treat pod state, readiness, logs, events, and storefront health as separate
  signals. An incident is recovered only after replacement readiness is verified.
- Persist incident changes atomically and preserve incident history across restarts.
- Keep AI credentials out of source control. Gemini configuration belongs in
  environment variables or Kubernetes Secrets.
- Do not log secrets, credentials, authorization headers, or pod-secret contents.
- The embedded frontend is in `cmd/server/web/index.html`; keep it dependency-free.
- Preserve real-time behavior. SSE, incident API updates, and local UI refreshes
  must remain consistent without requiring a page reload.

## AI behavior

- Gemini output must be parsed as structured JSON and validated locally.
- Invalid JSON, API errors, and missing API keys are explicit blocked/error states,
  not successful recovery states.
- Missing Gemini configuration may use the deterministic fallback, but it must be
  clearly labeled as fallback behavior.
- AI outage generation failures must not create pod changes or resolved incidents.
- Recovery actions remain policy-controlled by Go; model output cannot execute
  arbitrary shell commands or Kubernetes operations.

## Frontend behavior

- The console must show live pod readiness, incident state, and a clearly labeled
  customer-facing NovaStore preview.
- Incident cards must represent the exact backend state:
  - `Outage active`: real fault has been injected.
  - `Gemini triaging`: evidence is being correlated.
  - `Recovery in progress`: remediation is active but not verified.
  - `Recovered`: readiness was verified.
  - `Remediation blocked`: no verified healthy recovery occurred.
- Do not invent “how it was fixed” text for blocked or generation-failed incidents.
- Preserve expanded incident details and current scroll position during telemetry
  refreshes.

## Validation

Run the smallest relevant tests, then broader validation when changing shared
behavior:

```bash
go test ./...
go build ./...
```

For incident and Kubernetes changes, also run the targeted package tests:

```bash
go test ./cmd/server ./internal/k8s ./internal/ai
```

## Change delivery

- All changes intended for `main` MUST be delivered through a pull request.
- Never push commits directly to `main`, even when the change is small or urgent.
- Create or use a topic branch, push only that branch, and open a PR targeting
  `main`. Merge only through the PR after required checks pass.
- If you cannot create or update a PR, leave the work on the topic branch and
  report the blocker; do not bypass the PR process.

## Commit and release conventions

All commits in this repository MUST strictly follow the [Conventional Commits](https://www.conventionalcommits.org/) specification. Non-conforming commits fail CI and block release publishing.

### Differentiating regular pushes from breaking changes

1. **Breaking changes (MAJOR version bump, e.g. `v1.4.2` → `v2.0.0`)**:
   - Any modification that alters public API contracts, breaks backward compatibility in Kubernetes manifests, changes JSON schemas, or modifies behavior relied upon by clients or scripts.
   - **Syntax**: Place an exclamation mark `!` before the colon:
     - `feat!: <description>`
     - `fix(ai)!: <description>`
     - `refactor!: <description>`
   - **Alternative**: Add `BREAKING CHANGE: <details>` in the commit body.
   - Breaking changes are highlighted in `CHANGELOG.md` under `💥 Breaking Changes` and trigger a major release.

2. **Regular pushes (MINOR / PATCH version bump)**:
   - `feat: <description>` — New features (bumps **MINOR**, e.g. `v1.0.0` → `v1.1.0`).
   - `fix: <description>` — Bug fixes (bumps **PATCH**, e.g. `v1.0.0` → `v1.0.1`).
   - `refactor: <description>` — Refactoring without behavioral change (bumps **PATCH**).
   - `perf: <description>` — Performance improvements (bumps **PATCH**).
   - `chore: <description>` — Maintenance, dependencies, or tools (bumps **PATCH**).
   - `docs: <description>`, `test: <description>`, `ci: <description>` — Supporting changes.

### Automated validation & failure

- Automated release validation runs via `scripts/release.py` on push.
- If any commit does not conform to the syntax `<type>(<scope>): <subject>` or `<type>!: <subject>`, the validation script terminates with exit code `1` and fails CI.
- Never author or push free-form commit messages.
