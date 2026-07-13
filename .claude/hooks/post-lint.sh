#!/usr/bin/env bash
set -euo pipefail

input="$(cat)"
file="$(jq -r '.tool_input.file_path // .tool_input.path // empty' <<< "$input")"

# ── バックエンド: Go ────────────────────────────────────────────────
case "$file" in
  *.go)
    # 1. フォーマット（gofumpt: gofmt の厳格版）
    gofumpt -w "$file" >/dev/null 2>&1 || true
    # 2. Lint 自動修正 + 残存違反取得（golangci-lint）
    #    リンター集合は .golangci.yml が単一の出所 (ADR-0020)。
    dir="$(dirname "$file")"
    golangci-lint run --fix "$dir" >/dev/null 2>&1 || true
    diag="$(golangci-lint run "$dir" 2>&1 | head -20)" || true
    if [ -n "$diag" ]; then
      jq -Rn --arg msg "$diag" '{
        hookSpecificOutput: {
          hookEventName: "PostToolUse",
          additionalContext: $msg
        }
      }'
    fi
    exit 0
    ;;
esac

# 対象外ファイルはスキップ
exit 0
