#!/usr/bin/env bash
set -euo pipefail

# Sync public skills from installed skill root into agent-standard workspace folders
# (.kiro/skills, .agents/skills, .claude/skills) using symlinks — zero duplication.

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SRC="${LOOM_SKILLS_HOME:-$HOME/.gemini/config/skills}"

if [[ ! -d "$SRC" ]]; then
  echo "error: skill source directory not found: $SRC" >&2
  echo "Set LOOM_SKILLS_HOME to your installed skills folder." >&2
  exit 1
fi

PUBLIC_SKILLS=(
  impeccable
  caveman
  caveman-review
  caveman-commit
  caveman-explore
  antislop
  antislop-copywriting
  antislop-code
  test-driven-development
  playwright-testing
  humanizer
  systematic-debugging
  verification-before-completion
  ponytail
  ponytail-review
  react-best-practices
  composition-patterns
  owasp-security
  figcraft
  figcraft-builder
  figcraft-svg
  figcraft-icons
  figcraft-typography
  figcraft-prototyper
  figcraft-motion
  figcraft-review
)

TARGETS=(
  "$ROOT/.kiro/skills"
  "$ROOT/.agents/skills"
  "$ROOT/.claude/skills"
)

for target in "${TARGETS[@]}"; do
  mkdir -p "$target"
done

linked=0
missing=0
for sk in "${PUBLIC_SKILLS[@]}"; do
  if [[ -d "$SRC/$sk" ]]; then
    for target in "${TARGETS[@]}"; do
      ln -sfn "$SRC/$sk" "$target/$sk"
    done
    linked=$((linked + 1))
  else
    echo "warn: missing public skill '$sk' in $SRC" >&2
    missing=$((missing + 1))
  fi
done

echo "synced $linked public skills into .kiro/skills, .agents/skills, and .claude/skills ($missing missing)."
