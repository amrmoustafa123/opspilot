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
