#!/usr/bin/env bash
set -euo pipefail

# Idempotent installer for Loom's verified public skill repositories.
# Installs only missing skills into $LOOM_SKILLS_HOME (default: ~/.gemini/config/skills),
# then runs scripts/sync-skills.sh to symlink them into .kiro, .agents, and .claude.

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DST="${LOOM_SKILLS_HOME:-$HOME/.gemini/config/skills}"
mkdir -p "$DST"

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

install_from_repo() {
  local repo_url="$1"
  local subdir="$2"
  shift 2
  local names=("$@")

  local need=0
  for name in "${names[@]}"; do
    if [[ ! -d "$DST/$name" ]]; then
      need=1
      break
    fi
  done
  if [[ "$need" -eq 0 ]]; then
    echo "ok: already installed (${names[*]})"
    return 0
  fi

  local slug
  slug="$(basename "$repo_url" .git)"
  local clone_dir="$TMP/$slug"
  echo "fetching $repo_url ..."
  git clone --depth 1 --quiet "$repo_url" "$clone_dir"

  local base="$clone_dir"
  if [[ -n "$subdir" ]]; then
    base="$clone_dir/$subdir"
  fi

  for name in "${names[@]}"; do
    if [[ -d "$DST/$name" ]]; then
      continue
    fi
    if [[ -d "$base/$name" ]]; then
      cp -R "$base/$name" "$DST/$name"
      echo "installed: $name"
    elif [[ -d "$base/skills/$name" ]]; then
      cp -R "$base/skills/$name" "$DST/$name"
      echo "installed: $name"
    elif [[ -f "$base/SKILL.md" && "${#names[@]}" -eq 1 ]]; then
      cp -R "$base" "$DST/$name"
      echo "installed: $name"
    else
      echo "warn: skill '$name' not found inside $repo_url" >&2
    fi
  done
}

# Verified GitHub skill suites
install_from_repo "https://github.com/FauziFerdiansyah/skill-figcraft.git" "skills" \
  figcraft figcraft-builder figcraft-svg figcraft-icons figcraft-typography figcraft-prototyper figcraft-motion figcraft-review

install_from_repo "https://github.com/DietrichGebert/ponytail.git" "" \
  ponytail ponytail-review

install_from_repo "https://github.com/vercel-labs/agent-skills.git" "skills" \
  react-best-practices composition-patterns

install_from_repo "https://github.com/agamm/claude-code-owasp.git" "" \
  owasp-security

# Symlink all available skills into workspace agent folders
"$ROOT/scripts/sync-skills.sh"

# Report any optional/external skills still missing on this machine
OPTIONAL_CHECK=(
  impeccable caveman caveman-review caveman-commit caveman-explore
  antislop antislop-copywriting antislop-code
  test-driven-development playwright-testing humanizer
  systematic-debugging verification-before-completion
)
missing_opt=()
for sk in "${OPTIONAL_CHECK[@]}"; do
  if [[ ! -d "$DST/$sk" ]]; then
    missing_opt+=("$sk")
  fi
done
if [[ "${#missing_opt[@]}" -gt 0 ]]; then
  echo ""
  echo "note: install these additional skills into $DST if needed:"
  printf '  - %s\n' "${missing_opt[@]}"
fi
