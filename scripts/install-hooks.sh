#!/usr/bin/env bash
#
# install-hooks.sh
#
# Installs the repository's Git hooks into .git/hooks so that conventional
# commit messages are enforced on every commit.
#
# Hooks installed:
#   .git/hooks/commit-msg  -> validates commit message is conventional
#
# Usage:
#   ./scripts/install-hooks.sh
#
# Re-run this script after cloning or after .git/hooks is reset.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
GIT_HOOKS_DIR="$REPO_ROOT/.git/hooks"

if [[ ! -d "$GIT_HOOKS_DIR" ]]; then
  echo "ERROR: .git/hooks directory not found. Are you inside a Git repository?" >&2
  exit 1
fi

# ---------------------------------------------------------------------------
# commit-msg hook
# ---------------------------------------------------------------------------
COMMIT_MSG_HOOK="$GIT_HOOKS_DIR/commit-msg"

cat > "$COMMIT_MSG_HOOK" <<'EOF'
#!/usr/bin/env bash
#
# commit-msg (installed by scripts/install-hooks.sh)
# Enforces Conventional Commits on every commit message.
#
set -euo pipefail

HOOK_SCRIPT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)/scripts/validate-conventional-commit.sh"

if [[ ! -x "$HOOK_SCRIPT" ]]; then
  echo "ERROR: Commit validation script not found or not executable: $HOOK_SCRIPT" >&2
  exit 1
fi

exec "$HOOK_SCRIPT" "$1"
EOF

chmod +x "$COMMIT_MSG_HOOK"

echo "Installed Git hook: $COMMIT_MSG_HOOK"
echo "Conventional commit validation is now active."
echo ""
echo "Tip: Add 'scripts/install-hooks.sh' to your onboarding README so new"
echo "contributors run it after cloning."