package web

// Implements: DES-014, SPEC-057, DES-025

const allTemplates = `
{{define "head"}}
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>TDM — {{.Title}}</title>
<link rel="stylesheet" href="/style.css">
</head>
<body>
<nav>
  <a href="/" class="brand">TDM</a>
  <a href="/req">Requirements</a>
  <a href="/spec">Specs</a>
  <a href="/des">Designs</a>
  <a href="/adr">ADRs</a>
  <a href="/matrix">Matrix</a>
  <a href="/work">Work</a>
  <a href="/impact">Impact</a>
  <a href="/metrics">Metrics</a>
</nav>
<main>
{{end}}

{{define "foot"}}
</main>
</body>
</html>
{{end}}

{{define "dashboard"}}
{{template "head" map "Title" "Dashboard"}}
<h1>Project Dashboard</h1>

<div class="cards">
  <div class="card">
    <div class="card-label">Requirements</div>
    <div class="card-value">{{.CoveredReqs}}/{{.ActiveReqs}}</div>
    <div class="card-sub">covered ({{printf "%.0f" (pct .CoveredReqs .ActiveReqs)}}%)</div>
  </div>
  {{if .PlannedReqs}}
  <div class="card">
    <div class="card-label">Planned</div>
    <div class="card-value">{{.PlannedReqs}}</div>
    <div class="card-sub">registered, not started</div>
  </div>
  {{end}}
  <div class="card">
    <div class="card-label">Specs</div>
    <div class="card-value">{{.ImplSpecs}}/{{.TotalSpecs}}</div>
    <div class="card-sub">implemented</div>
  </div>
  <div class="card">
    <div class="card-label">Test Coverage</div>
    <div class="card-value">{{.TestedSpecs}}/{{.TestableSpecs}}</div>
    <div class="card-sub">verified ({{printf "%.0f" (pct .TestedSpecs .TestableSpecs)}}%)</div>
  </div>
  {{if .TotalDesigns}}
  <div class="card">
    <div class="card-label">Design Coverage</div>
    <div class="card-value">{{.TestedDesigns}}/{{.TestableDesigns}}</div>
    <div class="card-sub">designs tested ({{printf "%.0f" (pct .TestedDesigns .TestableDesigns)}}%)</div>
  </div>
  {{end}}
  <div class="card">
    <div class="card-label">Test Links</div>
    <div class="card-value">{{.LinkCount}}</div>
    <div class="card-sub">directives found</div>
  </div>
</div>

{{if .Violations}}
<h2>Violations ({{len .Violations}})</h2>
<table>
  <thead><tr><th>Type</th><th>ID</th><th>Detail</th></tr></thead>
  <tbody>
  {{range .Violations}}
  <tr class="violation"><td>{{.Type}}</td><td>{{.ID}}</td><td>{{.Detail}}</td></tr>
  {{end}}
  </tbody>
</table>
{{else}}
<div class="health-ok">Health: OK — no violations</div>
{{end}}
{{template "foot"}}
{{end}}

{{define "req"}}
{{template "head" map "Title" "Requirements"}}
<h1>Requirements</h1>
<table>
  <thead><tr><th>ID</th><th>Phase</th><th>Title</th><th>Status</th><th>Specs</th><th>Impl</th><th>Tested</th></tr></thead>
  <tbody>
  {{range .}}
  <tr>
    <td><a href="/req?id={{.Req.ID}}">{{.Req.ID}}</a></td>
    <td>{{.Req.Phase}}</td>
    <td>{{.Req.Title}}</td>
    <td><span class="badge badge-{{.Req.Status}}">{{.Req.Status}}</span></td>
    <td>{{.SpecCount}}</td>
    <td>{{.ImplCount}}</td>
    <td>{{.TestCount}}</td>
  </tr>
  {{end}}
  </tbody>
</table>
{{template "foot"}}
{{end}}

{{define "prose"}}{{if .}}<div class="prose">{{.}}</div>{{end}}{{end}}

{{define "sections"}}
{{if .}}
<h2>References</h2>
{{range .}}
<section class="refsec">
  <h3><a href="/source?file={{.File}}">{{.Ref}}</a></h3>
  {{if .Error}}<p class="reftext-missing">{{.Error}}</p>{{else}}<pre>{{.Body}}</pre>{{end}}
</section>
{{end}}
{{end}}
{{end}}

{{define "req-detail"}}
{{template "head" map "Title" .Req.ID}}
<h1>{{.Req.ID}}: {{.Req.Title}}</h1>
<dl>
  <dt>Status</dt><dd><span class="badge badge-{{.Req.Status}}">{{.Req.Status}}</span></dd>
  <dt>Phase</dt><dd>{{.Req.Phase}}</dd>
</dl>

{{template "prose" .Req.Description}}
{{template "sections" .Sections}}

<h2>Specs</h2>
{{if .Specs}}
<table>
  <thead><tr><th>ID</th><th>Title</th><th>Status</th><th>Tested</th></tr></thead>
  <tbody>
  {{range .Specs}}
  <tr>
    <td><a href="/spec?id={{.Spec.ID}}">{{.Spec.ID}}</a></td>
    <td>{{.Spec.Title}}</td>
    <td><span class="badge badge-{{.Spec.Status}}">{{.Spec.Status}}</span></td>
    <td>{{if .Tested}}&#10003;{{end}}</td>
  </tr>
  {{end}}
  </tbody>
</table>
{{else}}<p>None — this requirement is uncovered.</p>{{end}}
{{template "foot"}}
{{end}}

{{define "source"}}
{{template "head" map "Title" .File}}
<h1>{{.File}}</h1>
<table class="source">
  <tbody>
  {{range .Lines}}
  <tr{{if .Linked}} class="src-linked"{{else if .Heading}} class="src-heading"{{end}}>
    <td class="src-n">{{.N}}</td>
    <td class="src-t"><pre>{{.Text}}</pre></td>
  </tr>
  {{end}}
  </tbody>
</table>
{{template "foot"}}
{{end}}

{{define "spec-list"}}
{{template "head" map "Title" "Specifications"}}
<h1>Specifications</h1>
<table>
  <thead><tr><th>ID</th><th>Title</th><th>Status</th><th>Verify</th><th>Tested</th></tr></thead>
  <tbody>
  {{range .}}
  <tr>
    <td><a href="/spec?id={{.Spec.ID}}">{{.Spec.ID}}</a></td>
    <td>{{.Spec.Title}}</td>
    <td><span class="badge badge-{{.Spec.Status}}">{{.Spec.Status}}</span></td>
    <td>{{.Spec.Verify}}</td>
    <td>{{if .Tested}}&#10003;{{end}}</td>
  </tr>
  {{end}}
  </tbody>
</table>
{{template "foot"}}
{{end}}

{{define "spec-detail"}}
{{template "head" map "Title" .Spec.ID}}
<h1>{{.Spec.ID}}: {{.Spec.Title}}</h1>
<dl>
  <dt>Status</dt><dd><span class="badge badge-{{.Spec.Status}}">{{.Spec.Status}}</span></dd>
  <dt>Verify</dt><dd>{{.Spec.Verify}}</dd>
  {{if .Spec.ManualProcedure}}<dt>Manual Procedure</dt><dd><pre>{{.Spec.ManualProcedure}}</pre></dd>{{end}}
</dl>

{{template "prose" .Spec.Description}}

<h2>Requirements</h2>
{{if .Reqs}}
<ul>
{{range .Reqs}}<li><a href="/req?id={{.ID}}"><strong>{{.ID}}</strong></a> — {{.Title}}</li>{{end}}
</ul>
{{else}}<p>None linked.</p>{{end}}

{{template "sections" .Sections}}

{{if .Designs}}
<h2>Designs</h2>
<table>
  <thead><tr><th>ID</th><th>Title</th><th>Status</th><th>Tested</th></tr></thead>
  <tbody>
  {{range .Designs}}
  <tr>
    <td><a href="/des?id={{.Design.ID}}">{{.Design.ID}}</a></td>
    <td>{{.Design.Title}}</td>
    <td><span class="badge badge-{{.Design.Status}}">{{.Design.Status}}</span></td>
    <td>{{if .Tested}}&#10003;{{end}}</td>
  </tr>
  {{end}}
  </tbody>
</table>
{{end}}

<h2>Tests</h2>
{{if .Tests}}
<table>
  <thead><tr><th>File</th><th>Function</th></tr></thead>
  <tbody>
  {{range .Tests}}<tr><td><a href="/source?file={{.File}}">{{.File}}</a></td><td>{{.Func}}</td></tr>{{end}}
  </tbody>
</table>
{{else}}<p>No test links found.</p>{{end}}
{{template "foot"}}
{{end}}

{{define "des-list"}}
{{template "head" map "Title" "Designs"}}
<h1>Designs</h1>
<table>
  <thead><tr><th>ID</th><th>Title</th><th>Spec</th><th>Status</th><th>Verify</th><th>Impl</th><th>Tested</th></tr></thead>
  <tbody>
  {{range .}}
  <tr>
    <td><a href="/des?id={{.Design.ID}}">{{.Design.ID}}</a></td>
    <td>{{.Design.Title}}</td>
    <td><a href="/spec?id={{.Design.Spec}}">{{.Design.Spec}}</a></td>
    <td><span class="badge badge-{{.Design.Status}}">{{.Design.Status}}</span></td>
    <td>{{.Design.Verify}}</td>
    <td>{{if .Implemented}}&#10003;{{end}}</td>
    <td>{{if .Tested}}&#10003;{{end}}</td>
  </tr>
  {{end}}
  </tbody>
</table>
{{template "foot"}}
{{end}}

{{define "des-detail"}}
{{template "head" map "Title" .Design.ID}}
<h1>{{.Design.ID}}: {{.Design.Title}}</h1>
<dl>
  <dt>Spec</dt><dd><a href="/spec?id={{.Design.Spec}}">{{.Design.Spec}}</a>{{if .Spec.Title}} — {{.Spec.Title}}{{end}}</dd>
  <dt>Status</dt><dd><span class="badge badge-{{.Design.Status}}">{{.Design.Status}}</span></dd>
  <dt>Verify</dt><dd>{{.Design.Verify}}</dd>
</dl>

{{template "prose" .Design.Description}}
{{template "sections" .Sections}}

<h2>Implementing Files</h2>
{{if .ImplFiles}}
<ul>{{range .ImplFiles}}<li><a href="/source?file={{.}}">{{.}}</a></li>{{end}}</ul>
{{else}}<p>No implementation links found.</p>{{end}}

<h2>Tests</h2>
{{if .Tests}}
<table>
  <thead><tr><th>File</th><th>Function</th></tr></thead>
  <tbody>
  {{range .Tests}}<tr><td><a href="/source?file={{.File}}">{{.File}}</a></td><td>{{.Func}}</td></tr>{{end}}
  </tbody>
</table>
{{else}}<p>No test links found.</p>{{end}}
{{template "foot"}}
{{end}}

{{define "adr"}}
{{template "head" map "Title" "ADRs"}}
<h1>Architecture Decision Records</h1>

<p><a href="/adr/graph.svg" target="_blank">View dependency graph (SVG)</a></p>

<table>
  <thead><tr><th>#</th><th>Title</th><th>Status</th><th>Phase</th><th>Last Validated</th></tr></thead>
  <tbody>
  {{range .ADRs}}
  <tr>
    <td>{{printf "%04d" .Number}}</td>
    <td>{{.Title}}</td>
    <td><span class="badge badge-adr-{{adrStatusMark .Status}}">{{.Status}}</span></td>
    <td>{{.Phase}}</td>
    <td>{{.LastValid}}</td>
  </tr>
  {{end}}
  </tbody>
</table>
{{template "foot"}}
{{end}}

{{define "matrix"}}
{{template "head" map "Title" "Traceability Matrix"}}
<h1>Traceability Matrix</h1>
<div class="matrix-legend">
  <span class="mark-tested">&#9632; Implemented + Tested</span>
  <span class="mark-manual">&#9632; Manual</span>
  <span class="mark-planned">&#9632; Planned</span>
  <span class="mark-untested">&#9632; Untested</span>
</div>
{{$tested := .TestedSet}}
{{$designs := .DesignsBySpec}}
{{range .Rows}}
<div class="matrix-req">
  <h3>{{.Req.ID}} (phase {{.Req.Phase}}){{if eq .Req.Status "planned"}} <span class="badge badge-planned">planned</span>{{end}}</h3>
  <p>{{.Req.Title}}</p>
  {{if .Specs}}
  <div class="matrix-specs">
  {{range .Specs}}
    <span class="matrix-cell mark-{{matrixMark . $tested $designs}}" title="{{.ID}}: {{.Title}}">{{.ID}}</span>
  {{end}}
  </div>
  {{else}}
  <p class="no-specs">No specs linked</p>
  {{end}}
</div>
{{end}}
{{template "foot"}}
{{end}}

{{define "work"}}
{{template "head" map "Title" "Work Packages"}}
<h1>Work Packages</h1>
{{if .Works}}
<div class="work-list">
{{range .Works}}
<div class="work-card">
  <div class="work-header">
    <strong>{{.Name}}</strong>
    <span class="badge badge-{{.Status}}">{{.Status}}</span>
  </div>
  <div class="work-branch">{{.Branch}}</div>
  <div class="progress-bar">
    <div class="progress-fill" style="width: {{progressPct .}}%"></div>
  </div>
  <div class="work-tasks">{{.CompletedTasks}}/{{len .Tasks}} tasks</div>
</div>
{{end}}
</div>
{{else}}
<p>No work packages found.</p>
{{end}}
{{template "foot"}}
{{end}}

{{define "impact"}}
{{template "head" map "Title" "Impact Analysis"}}
<h1>Impact Analysis</h1>
<form method="get" action="/impact">
  <label for="file">File path:</label>
  <input type="text" name="file" id="file" placeholder="internal/foo/bar.go" size="60">
  <button type="submit">Analyze</button>
</form>
{{template "foot"}}
{{end}}

{{define "impact-result"}}
{{template "head" map "Title" "Impact Analysis"}}
<h1>Impact Analysis: {{.File}}</h1>
<form method="get" action="/impact">
  <label for="file">File path:</label>
  <input type="text" name="file" id="file" value="{{.File}}" size="60">
  <button type="submit">Analyze</button>
</form>

{{$specs := .Specs}}
{{$reqs := .Reqs}}
{{if $specs}}
<h2>Affected Specs ({{len $specs}})</h2>
<table>
  <thead><tr><th>ID</th><th>Title</th><th>Status</th><th>Verify</th></tr></thead>
  <tbody>
  {{range $specs}}
  <tr>
    <td><a href="/spec?id={{.ID}}">{{.ID}}</a></td>
    <td>{{.Title}}</td>
    <td>{{.Status}}</td>
    <td>{{.Verify}}</td>
  </tr>
  {{end}}
  </tbody>
</table>

<h2>Affected Requirements ({{len $reqs}})</h2>
<ul>
{{range $reqs}}<li><strong>{{.ID}}</strong> — {{.Title}}</li>{{end}}
</ul>
{{else}}
<p>No specs affected by this file.</p>
{{end}}
{{template "foot"}}
{{end}}

{{define "metrics"}}
{{template "head" map "Title" "Metrics"}}
<h1>Project Metrics</h1>
{{if .}}
<div style="overflow-x:auto;margin-bottom:2em">
  <img src="/metrics/chart.svg" alt="Metrics trend chart" style="max-width:100%;height:auto">
</div>
<table>
  <thead>
    <tr>
      <th>Timestamp</th>
      <th>Reqs (active)</th>
      <th>Planned</th>
      <th>Covered</th>
      <th>Specs</th>
      <th>Implemented</th>
      <th>Tested</th>
      <th>Links</th>
      <th>Violations</th>
    </tr>
  </thead>
  <tbody>
  {{range .}}
  <tr>
    <td>{{.Timestamp}}</td>
    <td>{{.ActiveReqCount}}</td>
    <td>{{.PlannedReqCount}}</td>
    <td>{{.CoveredReqs}}</td>
    <td>{{.SpecCount}}</td>
    <td>{{.ImplSpecs}}</td>
    <td>{{.TestedSpecs}}/{{.TestableSpecs}}</td>
    <td>{{.LinkCount}}</td>
    <td>{{.ViolationCount}}</td>
  </tr>
  {{end}}
  </tbody>
</table>
{{else}}
<p>No snapshots yet. Run <code>tdm snapshot</code> to record metrics.</p>
{{end}}
{{template "foot"}}
{{end}}
`
