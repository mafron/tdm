package web

// Implements: DES-016

import "net/http"

func (s *Server) handleCSS(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/css")
	_, _ = w.Write([]byte(cssContent))
}

const cssContent = `
*,*::before,*::after { box-sizing: border-box; margin: 0; padding: 0; }
:root {
  --bg: #fff; --fg: #1a1a2e; --muted: #6c757d;
  --border: #dee2e6; --card-bg: #f8f9fa; --nav-bg: #1a1a2e;
  --green: #28a745; --yellow: #ffc107; --orange: #fd7e14; --red: #dc3545; --blue: #007bff; --gray: #6c757d;
}
@media (prefers-color-scheme: dark) {
  :root {
    --bg: #1a1a2e; --fg: #e0e0e0; --muted: #999;
    --border: #333; --card-bg: #16213e; --nav-bg: #0f3460;
    --green: #4caf50; --yellow: #ffca28; --orange: #ff9800; --red: #ef5350; --blue: #42a5f5; --gray: #999;
  }
}
body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; background: var(--bg); color: var(--fg); line-height: 1.6; }
nav { display: flex; gap: 1rem; align-items: center; padding: 0.75rem 1.5rem; background: var(--nav-bg); }
nav a { color: #ccc; text-decoration: none; font-size: 0.9rem; }
nav a:hover { color: #fff; }
nav .brand { font-weight: 700; font-size: 1.1rem; color: #fff; margin-right: 1rem; }
main { max-width: 1200px; margin: 0 auto; padding: 1.5rem; }
h1 { margin-bottom: 1rem; font-size: 1.5rem; }
h2 { margin: 1.5rem 0 0.75rem; font-size: 1.2rem; }
h3 { margin: 0.5rem 0; font-size: 1rem; }

.cards { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 1rem; margin-bottom: 1.5rem; }
.card { background: var(--card-bg); border: 1px solid var(--border); border-radius: 8px; padding: 1.25rem; text-align: center; }
.card-label { font-size: 0.85rem; color: var(--muted); text-transform: uppercase; letter-spacing: 0.05em; }
.card-value { font-size: 2rem; font-weight: 700; margin: 0.25rem 0; }
.card-sub { font-size: 0.85rem; color: var(--muted); }

table { width: 100%; border-collapse: collapse; margin: 0.5rem 0 1.5rem; overflow-x: auto; display: block; }
thead { position: sticky; top: 0; }
th, td { padding: 0.5rem 0.75rem; text-align: left; border-bottom: 1px solid var(--border); font-size: 0.9rem; }
th { background: var(--card-bg); font-weight: 600; white-space: nowrap; }
tr:hover td { background: var(--card-bg); }
td a { color: var(--blue); }

.badge { display: inline-block; padding: 0.15em 0.5em; border-radius: 4px; font-size: 0.8rem; font-weight: 500; }
.badge-active, .badge-implemented, .badge-merged, .badge-completed { background: var(--green); color: #fff; }
.badge-planned, .badge-in-progress, .badge-in_progress { background: var(--yellow); color: #000; }
.badge-deferred, .badge-closed { background: var(--gray); color: #fff; }
.badge-dropped { background: var(--red); color: #fff; }
.badge-adr-\+ { background: var(--green); color: #fff; }
.badge-adr-\? { background: var(--yellow); color: #000; }
.badge-adr-S { background: var(--gray); color: #fff; }
.badge-adr-D { background: var(--red); color: #fff; }

.health-ok { padding: 1rem; background: var(--green); color: #fff; border-radius: 6px; text-align: center; font-weight: 600; margin-top: 1rem; }
.violation td { color: var(--red); }

dl { display: grid; grid-template-columns: auto 1fr; gap: 0.25rem 1rem; margin: 1rem 0; }
dt { font-weight: 600; color: var(--muted); }
dd { margin: 0; }
pre { background: var(--card-bg); padding: 0.75rem; border-radius: 4px; overflow-x: auto; font-size: 0.85rem; }

.matrix-legend { display: flex; gap: 1.5rem; margin-bottom: 1rem; font-size: 0.85rem; }
.mark-tested { color: var(--green); }
.mark-manual { color: var(--blue); }
.mark-planned { color: var(--yellow); }
.mark-untested { color: var(--red); }
.matrix-req { margin-bottom: 1rem; padding: 0.75rem; border: 1px solid var(--border); border-radius: 6px; }
.matrix-specs { display: flex; flex-wrap: wrap; gap: 0.5rem; margin-top: 0.5rem; }
.matrix-cell { padding: 0.25rem 0.5rem; border-radius: 4px; font-size: 0.8rem; font-weight: 500; cursor: default; }
.matrix-cell.mark-tested { background: #d4edda; color: #155724; }
.matrix-cell.mark-manual { background: #cce5ff; color: #004085; }
.matrix-cell.mark-planned { background: #fff3cd; color: #856404; }
.matrix-cell.mark-untested { background: #f8d7da; color: #721c24; }
.no-specs { color: var(--red); font-style: italic; }

.work-list { display: grid; grid-template-columns: repeat(auto-fill, minmax(300px, 1fr)); gap: 1rem; }
.work-card { background: var(--card-bg); border: 1px solid var(--border); border-radius: 8px; padding: 1rem; }
.work-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 0.25rem; }
.work-branch { font-size: 0.8rem; color: var(--muted); margin-bottom: 0.5rem; }
.progress-bar { height: 8px; background: var(--border); border-radius: 4px; overflow: hidden; }
.progress-fill { height: 100%; background: var(--green); transition: width 0.3s; }
.work-tasks { font-size: 0.85rem; color: var(--muted); margin-top: 0.25rem; }

form { margin: 1rem 0; display: flex; gap: 0.5rem; align-items: center; flex-wrap: wrap; }
input[type="text"] { padding: 0.4rem 0.6rem; border: 1px solid var(--border); border-radius: 4px; background: var(--bg); color: var(--fg); font-size: 0.9rem; }
button { padding: 0.4rem 1rem; background: var(--blue); color: #fff; border: none; border-radius: 4px; cursor: pointer; font-size: 0.9rem; }
button:hover { opacity: 0.9; }

ul { margin-left: 1.5rem; }
li { margin: 0.25rem 0; }

/* 台帳の散文と、参照先ドキュメントの節 (ADR-0019) */
.prose { margin: 1rem 0; padding: 0.75rem 1rem; border-left: 3px solid var(--blue); background: var(--card-bg); line-height: 1.6; }
.refsec { margin: 1rem 0; border: 1px solid var(--border); border-radius: 6px; overflow: hidden; }
.refsec h3 { margin: 0; padding: 0.5rem 0.75rem; background: var(--card-bg); border-bottom: 1px solid var(--border); font-size: 0.9rem; font-weight: 500; }
.refsec pre { margin: 0; padding: 0.75rem; overflow-x: auto; white-space: pre-wrap; }
.reftext-missing { margin: 0; padding: 0.75rem; color: var(--red); font-style: italic; }

/* 原文ビューア (SPEC-058) */
table.source { border-collapse: collapse; width: 100%; font-size: 0.85rem; }
table.source td { border: none; padding: 0 0.5rem; vertical-align: top; }
table.source pre { margin: 0; white-space: pre-wrap; word-break: break-word; }
.src-n { width: 1%; text-align: right; color: var(--muted); user-select: none; }
.src-linked { background: #fff3cd; }
.src-heading { font-weight: 600; }
`
