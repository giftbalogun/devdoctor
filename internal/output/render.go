package output

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/giftbalogun/devdoctor/pkg/checks"
)

type Format string

const (
	FormatTerminal Format = "terminal"
	FormatJSON     Format = "json"
	FormatMarkdown Format = "markdown"
	FormatHTML     Format = "html"
	FormatCSV      Format = "csv"
)

func Write(result checks.Result, format Format, path string, color bool) error {
	var body []byte
	var err error
	switch format {
	case FormatJSON:
		body, err = json.MarshalIndent(result, "", "  ")
	case FormatMarkdown:
		body = []byte(RenderMarkdown(result))
	case FormatHTML:
		body = []byte(RenderHTML(result))
	case FormatCSV:
		body, err = renderCSV(result)
	default:
		body = []byte(RenderTerminal(result, color))
	}
	if err != nil {
		return err
	}
	if path == "" {
		fmt.Print(string(body))
		if !strings.HasSuffix(string(body), "\n") {
			fmt.Println()
		}
		return nil
	}
	return os.WriteFile(path, body, 0o644)
}

func RenderTerminal(result checks.Result, color bool) string {
	title := lipgloss.NewStyle().Bold(true)
	pass := lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	warn := lipgloss.NewStyle().Foreground(lipgloss.Color("178"))
	fail := lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	if !color {
		title = lipgloss.NewStyle()
		pass = lipgloss.NewStyle()
		warn = lipgloss.NewStyle()
		fail = lipgloss.NewStyle()
	}

	status := string(result.Status)
	switch result.Status {
	case checks.StatusPass:
		status = pass.Render(status)
	case checks.StatusWarning:
		status = warn.Render(status)
	case checks.StatusFail:
		status = fail.Render(status)
	}

	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", title.Render("DevDoctor "+result.Name))
	fmt.Fprintf(&b, "Target: %s\n", result.Target)
	fmt.Fprintf(&b, "Health Score: %d%% %s\n\n", result.Score, status)
	for _, finding := range result.Findings {
		lineStatus := string(finding.Status)
		switch finding.Status {
		case checks.StatusPass:
			lineStatus = pass.Render(lineStatus)
		case checks.StatusWarning:
			lineStatus = warn.Render(lineStatus)
		case checks.StatusFail:
			lineStatus = fail.Render(lineStatus)
		}
		fmt.Fprintf(&b, "%s %s - %s\n", lineStatus, finding.Name, finding.Summary)
	}
	if len(result.Recommendations) > 0 {
		fmt.Fprintln(&b, "\nRecommendations")
		for i, rec := range result.Recommendations {
			fmt.Fprintf(&b, "%d. %s\n", i+1, rec)
		}
	}
	return b.String()
}

func RenderMarkdown(result checks.Result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# DevDoctor %s Report\n\n", result.Name)
	fmt.Fprintf(&b, "- Target: `%s`\n", result.Target)
	fmt.Fprintf(&b, "- Status: **%s**\n", result.Status)
	fmt.Fprintf(&b, "- Health Score: **%d%%**\n", result.Score)
	fmt.Fprintf(&b, "- Duration: `%s`\n\n", result.Duration)
	fmt.Fprintln(&b, "## Findings")
	fmt.Fprintln(&b)
	fmt.Fprintln(&b, "| Check | Status | Score | Summary |")
	fmt.Fprintln(&b, "| --- | --- | ---: | --- |")
	for _, finding := range result.Findings {
		fmt.Fprintf(&b, "| %s | %s | %d | %s |\n", escapePipe(finding.Name), finding.Status, finding.Score, escapePipe(finding.Summary))
	}
	if len(result.Recommendations) > 0 {
		fmt.Fprintln(&b)
		fmt.Fprintln(&b, "## Recommendations")
		fmt.Fprintln(&b)
		for i, rec := range result.Recommendations {
			fmt.Fprintf(&b, "%d. %s\n", i+1, rec)
		}
	}
	return b.String()
}

func RenderHTML(result checks.Result) string {
	var b strings.Builder
	fmt.Fprintln(&b, "<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\">")
	fmt.Fprintf(&b, "<title>DevDoctor %s Report</title>", html.EscapeString(result.Name))
	fmt.Fprintln(&b, `<meta name="viewport" content="width=device-width,initial-scale=1"><style>
body{font-family:Inter,system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif;margin:0;background:#f7f8fb;color:#17202a}
main{max-width:1080px;margin:0 auto;padding:40px 20px}.hero{background:#111827;color:#fff;padding:28px;border-radius:8px}
.score{font-size:56px;font-weight:800;margin:12px 0}.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(240px,1fr));gap:14px;margin:24px 0}
.card{background:#fff;border:1px solid #e6e8ef;border-radius:8px;padding:18px}.PASS{color:#047857}.WARNING{color:#b45309}.FAIL{color:#b91c1c}.INFO{color:#2563eb}
table{width:100%;border-collapse:collapse;background:#fff;border-radius:8px;overflow:hidden}th,td{text-align:left;padding:12px;border-bottom:1px solid #eef0f5}th{background:#eef2f7}
</style></head><body><main>`)
	fmt.Fprintf(&b, "<section class=\"hero\"><h1>DevDoctor %s</h1><p>%s</p><div class=\"score\">%d%%</div><strong class=\"%s\">%s</strong></section>", html.EscapeString(result.Name), html.EscapeString(result.Target), result.Score, result.Status, result.Status)
	fmt.Fprintln(&b, "<section class=\"grid\">")
	for _, finding := range result.Findings {
		fmt.Fprintf(&b, "<article class=\"card\"><h2>%s</h2><strong class=\"%s\">%s</strong><p>%s</p></article>", html.EscapeString(finding.Name), finding.Status, finding.Status, html.EscapeString(finding.Summary))
	}
	fmt.Fprintln(&b, "</section><section><h2>Recommendations</h2><ol>")
	for _, rec := range result.Recommendations {
		fmt.Fprintf(&b, "<li>%s</li>", html.EscapeString(rec))
	}
	fmt.Fprintln(&b, "</ol></section></main></body></html>")
	return b.String()
}

func renderCSV(result checks.Result) ([]byte, error) {
	buf := bytes.NewBuffer(nil)
	w := csv.NewWriter(buf)
	if err := w.Write([]string{"check", "status", "score", "summary"}); err != nil {
		return nil, err
	}
	for _, finding := range result.Findings {
		if err := w.Write([]string{finding.Name, string(finding.Status), fmt.Sprint(finding.Score), finding.Summary}); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

func escapePipe(s string) string {
	return strings.ReplaceAll(s, "|", "\\|")
}
