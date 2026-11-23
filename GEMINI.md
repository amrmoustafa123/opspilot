# Gemini Repository Guidance

When working in this repository, first read and follow `AGENTS.md`.

## Gemini-specific role

- Gemini is used for structured incident diagnosis and optional outage-plan
  generation.
- Gemini output is untrusted input. Parse and validate it in Go before any UI or
  Kubernetes behavior depends on it.
- Supported diagnosis actions are only `restart_pod`, `scale_up`, and `none`.
- Never imply that Gemini itself executed a pod deletion or scaling operation.
- Never claim a Gemini call succeeded when the API key is absent, the request
  failed, or structured JSON was not validated.

## Prompt and output safety

- Keep prompts evidence-based: pod logs, Kubernetes events, runbook text, severity,
  and target information.
- Do not include credentials or secrets in prompts or generated incident text.
- Return structured JSON with explicit fields for the diagnosis and its reasoning.
- If evidence is insufficient or generation fails, recommend `none` or return an
  explicit error state.
- Use deterministic fallback behavior when Gemini is unavailable, and label it
  clearly as fallback.

## Incident state rules

- API generation failure is not an outage and is not recovered.
- Recovery verification must use live Kubernetes readiness and NovaStore health,
  not Gemini text alone.
- Real incidents end with `Recovered` only after a replacement is ready and
  verified.
- Preserve `Remediation blocked` when no healthy replacement or bounded recovery
  could be verified.

## Commit conventions and release publishing

All commits in this repository MUST strictly follow [Conventional Commits](https://www.conventionalcommits.org/). Any commit that does not follow this format will fail CI validation immediately.

### Differentiating regular pushes and breaking changes

- **Regular pushes**:
  - `feat: <description>` — New feature (triggers **MINOR** release bump, e.g. `v1.1.0`).
  - `fix: <description>` — Bug fix (triggers **PATCH** release bump, e.g. `v1.0.1`).
  - `refactor: <description>` — Code change that neither fixes a bug nor adds a feature (**PATCH** bump).
  - `perf: <description>` — Performance improvement (**PATCH** bump).
  - `chore: <description>` — Build, tool, or dependency update (**PATCH** bump).
  - `docs: <description>`, `test: <description>`, `style: <description>`, `ci: <description>` — Documentation, test, or CI updates.

- **Breaking changes (MAJOR release bump, e.g. `v2.0.0`)**:
  Whenever a change breaks existing behavior, API contracts, JSON schemas, or Kubernetes manifests:
  - Add an exclamation mark `!` immediately before the colon:
    ```bash
    git commit -m "feat!: migrate incident analysis schema to v2"
    git commit -m "fix(api)!: alter chaos injection parameter format"
    git commit -m "refactor!: replace telemetry WebSocket with SSE"
    ```
  - OR include `BREAKING CHANGE: <explanation>` in the commit body:
    ```bash
    git commit -m "feat: restructure event stream" -m "BREAKING CHANGE: /api/events now sends typed payload envelopes."
    ```

### Strict enforcement

- Non-conventional commit messages (e.g. `update code`, `fix bugs`, `wip`, `changed file`) will **fail the release pipeline and CI validation**.
- When authoring commits, always use the prefix format `<type>(<optional-scope>): <description>`.

