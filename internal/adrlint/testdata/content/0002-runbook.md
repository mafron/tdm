---
last-validated: 2026-07-09
phase: current
---

# ADR-0002: Runbook commands in body

## Status
Accepted

## Context
背景。デプロイは kubectl rollout restart deploy/agent で行う。

## Alternatives Considered
なし。

## Decision
決定。

## Consequences
なし。

## Enforcement
- helm upgrade agent ./chart を実行
