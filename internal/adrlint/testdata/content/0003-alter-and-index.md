---
last-validated: 2026-07-09
phase: current
---

# ADR-0003: DDL statements outside code fences

## Status
Accepted

## Context
alter table sessions add column note text; を適用する。

## Alternatives Considered
なし。

## Decision
CREATE INDEX idx_sessions ON sessions(id); も必要。

## Consequences
なし。

## Enforcement
なし。
