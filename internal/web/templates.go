package web

import "html/template"

var pageTemplate = template.Must(template.New("page").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>AI Logging</title>
  <script src="https://unpkg.com/htmx.org@1.9.12"></script>
  <style>
    :root {
      --ink: #132238;
      --muted: #56657a;
      --line: #d7e0ea;
      --surface: #f4f7fb;
      --card: #ffffff;
      --accent: #d45b2c;
      --accent-soft: #fff1ea;
      --critical: #a82d2d;
      --warning: #9b6b12;
      --ok: #1e6a4b;
    }
    * { box-sizing: border-box; }
    body {
      margin: 0;
      font-family: Georgia, "Times New Roman", serif;
      background:
        radial-gradient(circle at top left, rgba(212,91,44,.10), transparent 30%),
        linear-gradient(180deg, #fffaf7 0%, var(--surface) 60%, #edf2f7 100%);
      color: var(--ink);
    }
    main {
      max-width: 1100px;
      margin: 0 auto;
      padding: 32px 20px 56px;
    }
    .hero {
      display: grid;
      gap: 12px;
      margin-bottom: 28px;
    }
    .eyebrow {
      display: inline-flex;
      width: fit-content;
      padding: 6px 10px;
      border-radius: 999px;
      background: var(--accent-soft);
      color: var(--accent);
      font-size: 12px;
      letter-spacing: .08em;
      text-transform: uppercase;
      font-weight: 700;
    }
    h1 {
      margin: 0;
      font-size: clamp(2.2rem, 5vw, 4rem);
      line-height: 1;
    }
    .subtitle {
      margin: 0;
      max-width: 760px;
      color: var(--muted);
      font-size: 1.05rem;
      line-height: 1.6;
    }
    .layout {
      display: grid;
      grid-template-columns: 360px 1fr;
      gap: 20px;
      align-items: start;
    }
    .panel {
      background: rgba(255,255,255,.86);
      border: 1px solid rgba(19,34,56,.08);
      border-radius: 20px;
      padding: 20px;
      box-shadow: 0 20px 40px rgba(19,34,56,.08);
      backdrop-filter: blur(8px);
    }
    label {
      display: block;
      margin-bottom: 14px;
      font-size: .95rem;
      font-weight: 700;
    }
    input[type="text"], select, textarea, input[type="file"] {
      width: 100%;
      margin-top: 8px;
      padding: 12px 14px;
      border: 1px solid var(--line);
      border-radius: 12px;
      font: inherit;
      background: #fff;
    }
    textarea {
      min-height: 180px;
      resize: vertical;
    }
    button {
      border: 0;
      border-radius: 12px;
      padding: 12px 18px;
      font: inherit;
      font-weight: 700;
      cursor: pointer;
      background: var(--accent);
      color: #fff;
    }
    .list {
      display: grid;
      gap: 16px;
    }
    .analysis-card {
      border: 1px solid var(--line);
      border-radius: 16px;
      padding: 16px;
      background: var(--card);
    }
    .meta {
      display: flex;
      flex-wrap: wrap;
      gap: 10px;
      margin-bottom: 12px;
      color: var(--muted);
      font-size: .9rem;
    }
    .badge {
      display: inline-flex;
      padding: 4px 10px;
      border-radius: 999px;
      background: var(--surface);
    }
    .severity-critical { color: var(--critical); }
    .severity-warning { color: var(--warning); }
    .severity-info { color: var(--ok); }
    pre {
      white-space: pre-wrap;
      background: #101822;
      color: #eef3f8;
      border-radius: 14px;
      padding: 16px;
      overflow: auto;
    }
    @media (max-width: 900px) {
      .layout { grid-template-columns: 1fr; }
    }
  </style>
</head>
<body>
  <main>
    <section class="hero">
      <span class="eyebrow">Senior SRE Review</span>
      <h1>AI logging and code analysis</h1>
      <p class="subtitle">Upload logs or paste code, enrich the investigation with semantic chunk retrieval, and publish an incident-ready report to Slack.</p>
      <p class="subtitle">OpenTelemetry ingestion is enabled for <strong>{{.ObservabilityInfo.SourceName}}</strong>, with scheduled processing every <strong>{{.ObservabilityInfo.ProcessInterval}}</strong>. Pending OTEL records: <strong>{{.ObservabilityInfo.PendingCount}}</strong>.</p>
    </section>

    <section class="layout">
      <form class="panel"
        hx-post="/api/v1/analyze"
        hx-target="#results"
        hx-swap="afterbegin"
        enctype="multipart/form-data">
        <label>Title
          <input type="text" name="title" placeholder="Checkout error burst">
        </label>
        <label>Kind
          <select name="kind">
            <option value="log">Log analysis</option>
            <option value="code">Code review</option>
          </select>
        </label>
        <label>File upload
          <input type="file" name="file">
        </label>
        <label>Or paste content
          <textarea name="raw_text" placeholder="Paste logs or code here"></textarea>
        </label>
        <button type="submit">Run analysis</button>
      </form>

      <section id="results" class="list">
        {{range .Analyses}}
          {{template "analysis" .}}
        {{else}}
          <article class="panel">
            <h2>No analyses yet</h2>
            <p class="subtitle">Submit a log file or source snippet to generate the first report.</p>
          </article>
        {{end}}
      </section>
    </section>
  </main>
</body>
</html>`))

func init() {
	template.Must(pageTemplate.New("analysis").Parse(`<article class="analysis-card">
  <div class="meta">
    <span class="badge">{{.Kind}}</span>
    <span class="badge severity-{{.Severity}}">{{.Severity}}</span>
    <span>{{.CreatedAt.Format "2006-01-02 15:04:05Z07:00"}}</span>
    <span>{{.Model}}</span>
  </div>
  <h2>{{.Title}}</h2>
  <p>{{.Summary}}</p>
  <h3>Recommendations</h3>
  <ul>
    {{range .Recommendations}}<li>{{.}}</li>{{end}}
  </ul>
  <h3>Report</h3>
  <pre>{{.ReportMarkdown}}</pre>
  <button
    hx-post="/api/v1/analyses/{{.ID}}/notify/slack"
    hx-target="#notify-{{.ID}}"
    hx-swap="innerHTML">Send to Slack</button>
  <div id="notify-{{.ID}}"></div>
</article>`))
}
