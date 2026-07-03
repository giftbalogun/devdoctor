package output

import (
	"strings"
	"testing"

	"github.com/giftbalogun/devdoctor/pkg/checks"
)

func TestRenderMarkdown(t *testing.T) {
	result := checks.Result{
		Name:   "Website",
		Target: "https://example.com",
		Status: checks.StatusPass,
		Score:  96,
		Findings: []checks.Finding{{
			Name:    "TLS",
			Status:  checks.StatusPass,
			Score:   100,
			Summary: "Certificate is valid",
		}},
	}
	got := RenderMarkdown(result)
	if !strings.Contains(got, "DevDoctor Website Report") {
		t.Fatalf("missing title: %s", got)
	}
	if !strings.Contains(got, "| TLS | PASS | 100 | Certificate is valid |") {
		t.Fatalf("missing finding row: %s", got)
	}
}
