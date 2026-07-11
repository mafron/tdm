#!/usr/bin/env bash
set -euo pipefail

input="$(cat)"
file="$(jq -r '.tool_input.file_path // .tool_input.path // empty' <<< "$input")"

# ── フロントエンド: React / TypeScript ──────────────────────────────
case "$file" in
  *.ts|*.tsx|*.js|*.jsx)
    # 1. フォーマット（Biome）
    npx biome format --write "$file" >/dev/null 2>&1 || true
    # 2. Lint 自動修正（Oxlint）
    npx oxlint --fix "$file" >/dev/null 2>&1 || true
    # 3. 残存違反を取得してフィードバック
    diag="$(npx oxlint "$file" 2>&1 | head -20)"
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

# ── バックエンド: Python ────────────────────────────────────────────
case "$file" in
  *.py)
    # 1. フォーマット（ruff format）
    ~/.local/bin/ruff format "$file" >/dev/null 2>&1 || true
    # 2. Lint 自動修正（ruff check）
    ~/.local/bin/ruff check --fix "$file" >/dev/null 2>&1 || true
    # 3. 残存違反を取得してフィードバック
    diag="$(~/.local/bin/ruff check "$file" 2>&1 | head -20)" || true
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