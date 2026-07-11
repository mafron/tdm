# Session B ハンドオフプロンプト

次セッションの冒頭にそのまま貼り付けて使う。

---

TDM (Go製トレーサビリティツール、/home/mafron/Repo/tdm) の設計層 (Design) 導入の
セッション B を実施する。CLI/Web への DES 露出と移行の完全化が目的。

## 前提 (セッション A 完了済み、PR #2 でマージ済み)

- ADR-0007 (設計層 + ADR enforces リンケージ)、`docs/spec/designs.yaml` (17 DES)
- モデル: `model.Design`、`Ledger.Designs`、`Violation.Severity` (warning は exit code に影響しない)
- チェッカー: orphan/untested/unimplemented-design、granularity-gap (warning)、
  design-bypass (--strict 時のみ)、adr-dangling-enforces。既存チェックは DES 対応済み
- `cmd/tdm` と `internal/web` の Implements/Verifies は DES-NNN に張り替え済み
- 自己チェックは `tdm check` / `--strict` とも通過 (SPEC-001 への granularity-gap warning 1件は既知)

## 実施内容

### 1. `tdm des [ID]` コマンド
- `cmd_req.go` / `cmd_spec.go` のパターンに従い一覧/詳細表示
- 詳細では親 SPEC、verify/status、Implements/Verifies 済みファイル・テストを表示
- main.go の dispatch と usage に追加。テストは main_test.go パターン (Verifies: 新 DES または SPEC)

### 2. 既存コマンドの DES 対応
- `tdm matrix`: SPEC 行の下に DES 内訳 (impl/test 有無) を表示
- `tdm spec ID`: 当該 SPEC の DES 一覧を表示
- `tdm json`: designs は出力済み (セッション A)。design→test/impl リンクの集計を追加するか検討
- dashboard (`cmdDashboard`): 設計カバレッジ (tested designs / testable designs) を1行追加

### 3. Web ダッシュボード
- `/des` 一覧 + `/des/{id}` 詳細エンドポイント (handlers.go / templates.go / server.go のルーティング)
- 既存ページ: spec 詳細に DES 内訳、dashboard に設計カバレッジ
- server_test.go パターンでテスト (Verifies: DES-012/013/014 の該当分)

### 4. `tdm init` テンプレート
- `cmd_init.go` の entries に `docs/spec/designs.yaml` (`designs: []`) を level 2 で追加
- init の Next steps 文言に DES を反映

### 5. スナップショット設計メトリクス
- `internal/snapshot`: designs 数、tested/implemented design 数を追加 (既存 JSONL 互換に注意)

### 6. 移行の完全化
- 既存 ADR (0001..0006) に `enforces` frontmatter を付与 (本文は編集禁止、frontmatter のみ可)
  - 例: ADR-0005 → SPEC-021..027、ADR-0006 → SPEC-028..032。0001..0004 は該当 SPEC を調査して付与
- SPEC-001 の granularity-gap warning 解消: SPEC-001 (model.go / reflist.go / checker.go の3ファイル) を
  DES 分解するか、タグ見直しで 2 ファイル以下にする
- design-bypass のデフォルト昇格 (strict 不要化) を検討: 昇格するなら ADR-0007 の
  frontmatter/Status 以外は編集できないため、判断メモは work package 側に記録

### 7. 台帳更新
- 新機能分の SPEC (SPEC-037〜) または既存 SPEC-032 (表示系) / DES の追加を判断
- `docs/work/design-layer/` を継続使用するか `docs/work/design-layer-b/` を新設

## 作業ルール
- CLAUDE.md / work-rule スキルに従う (TDD、feature ブランチ、機能境界コミット、
  コミットフォーマット `[spec:<slug> task:T-N]`)
- main 直コミット禁止。`.claude/` の git 操作禁止
- 完了条件: go test -race -cover / golangci-lint / tdm check / --strict / lint-adr / lint-work 全通過

## 参照
- ADR-0007: docs/adr/0007-design-layer-and-adr-linkage.md
- 元プラン: /home/mafron/.claude/plans/tdm-quizzical-sloth.md (セッション B 節)
- セッション A プラン: /home/mafron/.claude/plans/tdm-go-home-mafron-repo-tdm-design-effervescent-acorn.md
