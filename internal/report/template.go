package report

const htmlTemplate = `<!doctype html>
<html>
<head>
  <meta charset="utf-8" />
  <title>Test Report</title>
  <style>
    body { font-family: Arial, sans-serif; margin: 24px; }
    .tc { margin: 16px 0; padding: 12px; border: 1px solid #ddd; border-radius: 8px; }
    .pass { color: #1b7f2a; font-weight: bold; }
    .fail { color: #b00020; font-weight: bold; }
    .info { color: #1f4b99; font-weight: bold; }
    .step { margin: 6px 0; }
    a { text-decoration: none; }
    .thumb { display: block; margin-top: 6px; max-width: 900px; border: 1px solid #ddd; border-radius: 8px; }
  </style>
</head>
<body>
  <h2>UI Test Report</h2>
  <div>Started: {{.StartedAt}}</div>
  <div>Ended: {{.EndedAt}}</div>

  {{range .Tests}}
  <div class="tc">
    <h3>{{.Name}}</h3>
    {{range .Steps}}
      <div class="step">
        <span>[{{.Time}}]</span>
        {{if eq .Status "PASS"}}<span class="pass">PASS</span>{{end}}
        {{if eq .Status "FAIL"}}<span class="fail">FAIL</span>{{end}}
        {{if eq .Status "INFO"}}<span class="info">INFO</span>{{end}}
        <span> — {{.Message}}</span>

        {{if .Screenshot}}
          — <a href="{{.Screenshot}}" target="_blank">open screenshot</a>
          <img class="thumb" src="{{.Screenshot}}" alt="screenshot" />
        {{end}}
      </div>
    {{end}}
  </div>
  {{end}}
</body>
</html>`
