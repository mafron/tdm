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
    #    推奨リンター: staticcheck, gosec, errcheck, revive, govet,
    #                  gofumpt, gci, modernize
    dir="$(dirname "$file")"
    golangci-lint run --fix \
      --enable staticcheck,gosec,errcheck,revive,govet \
      "$dir" >/dev/null 2>&1 || true
    diag="$(golangci-lint run \
      --enable staticcheck,gosec,errcheck,revive,govet \
      "$dir" 2>&1 | head -20)" || true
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
