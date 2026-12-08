#!/usr/bin/env python3
"""
Automated Semantic Versioning, Changelog Generator, and GitHub Release Publisher.
Supports Conventional Commits:
  - Breaking Changes: 'feat!:', 'fix!:', or 'BREAKING CHANGE:' in message -> MAJOR bump
  - Features: 'feat:' or 'feat(...):' -> MINOR bump
  - Fixes / Others: 'fix:', 'perf:', 'refactor:', 'chore:' -> PATCH bump
"""

import argparse
import datetime
import os
import re
import subprocess
import sys

REPO_ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
REPO_URL = "https://github.com/amrmoustafa123/opspilot"
INITIAL_VERSION = "v1.0.0"


def run(cmd, capture=True, check=True):
    res = subprocess.run(cmd, stdout=subprocess.PIPE if capture else None,
                         stderr=subprocess.PIPE if capture else None,
                         text=True, shell=isinstance(cmd, str), cwd=REPO_ROOT)
    if check and res.returncode != 0:
        err = res.stderr.strip() if res.stderr else f"Exit code {res.returncode}"
        raise RuntimeError(f"Command failed ({cmd}): {err}")
    return res.stdout.strip() if capture else ""


def get_latest_tag():
    try:
        tags = run("git tag --list 'v*' --sort=-v:refname").splitlines()
        for t in tags:
            if re.match(r'^v\d+\.\d+\.\d+$', t.strip()):
                return t.strip()
    except Exception:
        pass
    return None


def parse_semver(tag):
    m = re.match(r'^v?(\d+)\.(\d+)\.(\d+)$', tag)
    if not m:
        return 1, 0, 0
    return int(m.group(1)), int(m.group(2)), int(m.group(3))


def bump_semver(major, minor, patch, bump_type):
    if bump_type == "major":
        return major + 1, 0, 0
    elif bump_type == "minor":
        return major, minor + 1, 0
    else:
        return major, minor, patch + 1


def get_commits_since(tag):
    rev_range = f"{tag}..HEAD" if tag else "HEAD"
    log_format = "%H%x00%s%x00%b"
    raw = run(f"git log {rev_range} --no-merges --pretty=format:'{log_format}'")
    if not raw:
        return []

    commits = []
    for entry in raw.split("\n"):
        parts = entry.strip("'").split("\x00")
        if len(parts) >= 2:
            chash = parts[0]
            subject = parts[1]
            body = parts[2] if len(parts) > 2 else ""
            if subject.startswith("chore(release):") or "[skip ci]" in subject:
                continue
            commits.append({"hash": chash, "subject": subject, "body": body})
    return commits


CONVENTIONAL_REGEX = re.compile(
    r'^(feat|fix|refactor|perf|style|test|docs|chore|ci|build)(\([a-zA-Z0-9_\-\.\/ ]+\))?(!)?:\s+.+$'
)


def validate_conventional_commits(commits):
    invalid = []
    for c in commits:
        subj = c["subject"].strip()
        if subj.startswith("chore(release):") or "[skip ci]" in subj:
            continue
        if not CONVENTIONAL_REGEX.match(subj):
            invalid.append(c)

    if invalid:
        print("\n" + "=" * 65)
        print("❌ COMMIT VALIDATION FAILED")
        print("The following commit(s) do NOT adhere to Conventional Commits:")
        print("=" * 65)
        for c in invalid:
            print(f"  - [{c['hash'][:7]}] {c['subject']}")
        print("\nRequired Format:")
        print("  <type>(<optional-scope>): <description>")
        print("\nAllowed Types:")
        print("  feat     : New feature (triggers MINOR version bump, e.g. v1.1.0)")
        print("  fix      : Bug fix (triggers PATCH version bump, e.g. v1.0.1)")
        print("  refactor : Code change with no new feature or fix (PATCH bump)")
        print("  perf     : Performance improvement (PATCH bump)")
        print("  chore    : Build/tooling/dependency updates (PATCH bump)")
        print("  docs     : Documentation changes only (PATCH bump)")
        print("  test     : Adding or updating tests (PATCH bump)")
        print("  ci       : CI/CD configuration (PATCH bump)")
        print("  style    : Formatting/styling with no logic change (PATCH bump)")
        print("\nBreaking Changes (triggers MAJOR version bump, e.g. v2.0.0):")
        print("  Add '!' immediately before the colon:")
        print("    feat!: redesign chaos API endpoint")
        print("    fix(ai)!: change error JSON response structure")
        print("  OR include 'BREAKING CHANGE: <explanation>' in the commit body.")
        print("=" * 65 + "\n")
        sys.exit(1)


def categorize_commits(commits):
    validate_conventional_commits(commits)
    breaking = []
    features = []
    fixes = []
    maintenance = []

    highest_bump = "patch"

    for c in commits:
        subj = c["subject"]
        body = c["body"]
        full_text = f"{subj}\n{body}"

        # Detect breaking change
        is_breaking = False
        breaking_desc = ""
        if re.search(r'^[a-zA-Z]+(\([^)]+\))?!:', subj):
            is_breaking = True
        m_break = re.search(r'BREAKING CHANGE:\s*(.+)', full_text)
        if m_break:
            is_breaking = True
            breaking_desc = m_break.group(1).strip()

        if is_breaking:
            highest_bump = "major"
            breaking.append((c, breaking_desc))
            continue

        if re.match(r'^feat(\([^)]+\))?:', subj, re.IGNORECASE):
            if highest_bump != "major":
                highest_bump = "minor"
            features.append(c)
        elif re.match(r'^fix(\([^)]+\))?:', subj, re.IGNORECASE):
            fixes.append(c)
        else:
            maintenance.append(c)

    return {
        "highest_bump": highest_bump,
        "breaking": breaking,
        "features": features,
        "fixes": fixes,
        "maintenance": maintenance,
    }


def format_grouped_commits(commits):
    from collections import defaultdict
    grouped = defaultdict(list)
    for c in commits:
        grouped[c["subject"].strip()].append(c["hash"])

    lines = []
    for subject, hashes in sorted(grouped.items()):
        hash_links = ", ".join([f"[`{h[:7]}`]({REPO_URL}/commit/{h})" for h in hashes])
        lines.append(f"- {subject} ({hash_links})")
    return lines


def generate_release_notes(version, date_str, categorized):
    sections = []
    sections.append(f"## [{version}] - {date_str}\n")

    if categorized["breaking"]:
        sections.append("### 💥 Breaking Changes\n")
        for c, desc in categorized["breaking"]:
            item = format_commit_item(c)
            if desc:
                item += f"\n  > **Breaking:** {desc}"
            sections.append(item)
        sections.append("")

    if categorized["features"]:
        sections.append("### 🚀 Features\n")
        sections.extend(format_grouped_commits(categorized["features"]))
        sections.append("")

    if categorized["fixes"]:
        sections.append("### 🐛 Bug Fixes\n")
        sections.extend(format_grouped_commits(categorized["fixes"]))
        sections.append("")

    if categorized["maintenance"]:
        sections.append("### 🛠️ Maintenance & Refactoring\n")
        sections.extend(format_grouped_commits(categorized["maintenance"]))
        sections.append("")

    return "\n".join(sections).strip() + "\n"


def update_changelog_file(release_notes, changelog_path="CHANGELOG.md"):
    header = "# Changelog\n\nAll notable changes to OpsPilot will be documented in this file.\nThis project follows [Semantic Versioning](https://semver.org/).\n\n"

    existing = ""
    if os.path.exists(changelog_path):
        with open(changelog_path, "r", encoding="utf-8") as f:
            existing = f.read()

    if existing.startswith("# Changelog"):
        # Strip header from existing
        body = re.sub(r"^# Changelog.*?\n\n+", "", existing, flags=re.DOTALL)
        new_content = header + release_notes + "\n" + body
    else:
        new_content = header + release_notes + ("\n" + existing if existing else "")

    with open(changelog_path, "w", encoding="utf-8") as f:
        f.write(new_content)


def main():
    parser = argparse.ArgumentParser(description="Auto Versioning, Changelog & Release")
    parser.add_argument("--dry-run", action="store_true", help="Print plan without modifying files, git or GitHub")
    args = parser.parse_args()

    latest_tag = get_latest_tag()
    print(f"Latest tag: {latest_tag or 'None (initial release)'}")

    commits = get_commits_since(latest_tag)
    if not commits:
        print("No new commits found since last tag. Nothing to release.")
        sys.exit(0)

    print(f"Found {len(commits)} commits to process.")
    categorized = categorize_commits(commits)
    bump_type = categorized["highest_bump"]
    print(f"Calculated bump type: {bump_type.upper()}")

    if latest_tag:
        major, minor, patch = parse_semver(latest_tag)
        next_major, next_minor, next_patch = bump_semver(major, minor, patch, bump_type)
        next_version = f"v{next_major}.{next_minor}.{next_patch}"
    else:
        next_version = INITIAL_VERSION

    today = datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%d")
    release_notes = generate_release_notes(next_version, today, categorized)

    print("\n" + "=" * 50)
    print(f"Target Version: {next_version}")
    print("Release Notes:")
    print("=" * 50)
    print(release_notes)
    print("=" * 50)

    if args.dry_run:
        print("\n[DRY RUN] No changes were made.")
        return

    # 1. Update CHANGELOG.md
    update_changelog_file(release_notes)
    print("Updated CHANGELOG.md")

    # 2. Commit and Tag
    run(["git", "config", "user.name", "github-actions[bot]"])
    run(["git", "config", "user.email", "github-actions[bot]@users.noreply.github.com"])
    run(["git", "add", "CHANGELOG.md"])
    commit_msg = f"chore(release): {next_version} [skip ci]"
    run(["git", "commit", "-m", commit_msg])
    run(["git", "tag", "-a", next_version, "-m", f"Release {next_version}"])

    # Push to origin
    run(["git", "push", "origin", "main", "--follow-tags"])
    print(f"Pushed commit and tag {next_version} to main")

    # 3. Create GitHub Release using gh CLI if available
    gh_token = os.environ.get("GITHUB_TOKEN")
    if gh_token or run("which gh", check=False):
        notes_file = ".release_notes.tmp"
        with open(notes_file, "w", encoding="utf-8") as f:
            f.write(release_notes)
        try:
            run(f"gh release create {next_version} -F {notes_file} --title '{next_version}'")
            print(f"Created GitHub Release {next_version}")
        finally:
            if os.path.exists(notes_file):
                os.remove(notes_file)
    else:
        print("Note: GitHub CLI (gh) or GITHUB_TOKEN not present; tag pushed.")


if __name__ == "__main__":
    main()
