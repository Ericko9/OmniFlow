#!/usr/bin/env bash
# =============================================================================
# OmniFlow Conventional Commits Validator
# Memastikan setiap pesan commit mengikuti format standar:
# <type>(<optional-scope>): <description>
# =============================================================================
set -e

COMMIT_MSG_FILE="${1:-}"
if [ -z "$COMMIT_MSG_FILE" ] || [ ! -f "$COMMIT_MSG_FILE" ]; then
    echo "Usage: verify-commit-msg.sh <commit-msg-file>"
    exit 1
fi

COMMIT_MSG=$(head -n 1 "$COMMIT_MSG_FILE")

# Izinkan commit merge otomatis dari Git
if [[ "$COMMIT_MSG" =~ ^Merge\ .* ]]; then
    exit 0
fi

PATTERN="^(feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert)(\([a-zA-Z0-9_-]+\))?!?: .+"

if ! [[ "$COMMIT_MSG" =~ $PATTERN ]]; then
    echo "❌ ERROR: Format pesan commit tidak sesuai standar Conventional Commits!"
    echo "   Pesan Anda : '$COMMIT_MSG'"
    echo "   Format     : <type>(<scope>): <deskripsi singkat>"
    echo "   Contoh     : feat(auth): implement dual-token jwt rotation"
    exit 1
fi

exit 0
