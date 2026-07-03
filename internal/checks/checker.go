package checks

import (
	"encoding/json"

	public "github.com/giftbalogun/devdoctor/pkg/checks"
	"github.com/giftbalogun/devdoctor/internal/output"
)

type BaseChecker struct {
	LastResult public.Result
}

func (b *BaseChecker) Score() int {
	return b.LastResult.Score
}

func (b *BaseChecker) Recommendations() []string {
	return b.LastResult.Recommendations
}

func (b *BaseChecker) JSON() ([]byte, error) {
	return json.MarshalIndent(b.LastResult, "", "  ")
}

func (b *BaseChecker) Markdown() ([]byte, error) {
	return []byte(output.RenderMarkdown(b.LastResult)), nil
}

func (b *BaseChecker) HTML() ([]byte, error) {
	return []byte(output.RenderHTML(b.LastResult)), nil
}

func ClampScore(score int) int {
	if score < 0 {
		return 0
	}
	if score > 100 {
		return 100
	}
	return score
}

func StatusFromScore(score int) public.Status {
	switch {
	case score >= 90:
		return public.StatusPass
	case score >= 70:
		return public.StatusWarning
	default:
		return public.StatusFail
	}
}
