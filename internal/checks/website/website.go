package website

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	base "github.com/giftbalogun/devdoctor/internal/checks"
	"github.com/giftbalogun/devdoctor/pkg/checks"
)

const maxBodyBytes = 2 << 20

type Checker struct {
	base.BaseChecker
	target  string
	runtime checks.Runtime
	client  *http.Client
}

func New(target string, runtime checks.Runtime) *Checker {
	if runtime.Timeout == 0 {
		runtime.Timeout = 10 * time.Second
	}
	if runtime.UserAgent == "" {
		runtime.UserAgent = "DevDoctor/0.1.0"
	}
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   runtime.Timeout,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		TLSHandshakeTimeout: runtime.Timeout,
		ForceAttemptHTTP2:   true,
	}
	if runtime.Proxy != "" {
		if proxyURL, err := url.Parse(runtime.Proxy); err == nil {
			transport.Proxy = http.ProxyURL(proxyURL)
		}
	}
	client := &http.Client{Timeout: runtime.Timeout, Transport: transport}
	if !runtime.FollowRedirects {
		client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		}
	}
	return &Checker{target: normalizeURL(target), runtime: runtime, client: client}
}

func (c *Checker) Name() string {
	return "Website"
}

func (c *Checker) Description() string {
	return "Analyzes website availability, performance, TLS, headers, compression, caching, SEO, robots, sitemap, and basic link health."
}

func (c *Checker) Category() checks.Category {
	return checks.CategoryWebsite
}

func (c *Checker) Run() (checks.Result, error) {
	started := time.Now()
	result := checks.Result{
		Name:        c.Name(),
		Description: c.Description(),
		Category:    c.Category(),
		Target:      c.target,
		StartedAt:   started,
	}

	ctx, cancel := context.WithTimeout(context.Background(), c.runtime.Timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.target, nil)
	if err != nil {
		return result, err
	}
	req.Header.Set("User-Agent", c.runtime.UserAgent)
	req.Header.Set("Accept-Encoding", "gzip, br, deflate")

	requestStarted := time.Now()
	resp, err := c.client.Do(req)
	if err != nil {
		return result, err
	}
	defer resp.Body.Close()
	body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if readErr != nil {
		return result, readErr
	}
	elapsed := time.Since(requestStarted)
	bodyText := string(body)

	findings := []checks.Finding{
		availabilityFinding(resp, elapsed),
		performanceFinding(elapsed),
		httpVersionFinding(resp),
		tlsFinding(resp),
		securityHeadersFinding(resp),
		compressionFinding(resp),
		cachingFinding(resp),
		cookieFinding(resp),
		seoFinding(bodyText),
		socialFinding(bodyText),
		accessibilityFinding(bodyText),
	}

	robotsFinding, sitemapFinding := c.robotsAndSitemap(ctx, resp.Request.URL)
	findings = append(findings, robotsFinding, sitemapFinding)
	findings = append(findings, mixedContentFinding(resp.Request.URL, bodyText))
	findings = append(findings, c.linkFinding(ctx, resp.Request.URL, bodyText))

	result.Findings = findings
	result.Score = score(findings)
	result.Status = base.StatusFromScore(result.Score)
	result.Recommendations = recommendations(findings)
	result.Duration = time.Since(started)
	c.LastResult = result
	return result, nil
}

func availabilityFinding(resp *http.Response, elapsed time.Duration) checks.Finding {
	status := checks.StatusPass
	score := 100
	summary := fmt.Sprintf("HTTP %d returned in %s", resp.StatusCode, elapsed.Round(time.Millisecond))
	if resp.StatusCode >= 500 {
		status, score = checks.StatusFail, 0
	} else if resp.StatusCode >= 400 {
		status, score = checks.StatusWarning, 60
	}
	return checks.Finding{Name: "Availability", Status: status, Score: score, Summary: summary, Duration: elapsed}
}

func performanceFinding(elapsed time.Duration) checks.Finding {
	score := 100
	status := checks.StatusPass
	summary := "Response time is excellent"
	switch {
	case elapsed > 3*time.Second:
		score, status, summary = 45, checks.StatusFail, "Response time is slower than 3 seconds"
	case elapsed > time.Second:
		score, status, summary = 75, checks.StatusWarning, "Response time is above 1 second"
	}
	return checks.Finding{Name: "Response Time", Status: status, Score: score, Summary: summary, Details: map[string]string{"duration": elapsed.String()}}
}

func httpVersionFinding(resp *http.Response) checks.Finding {
	score := 90
	status := checks.StatusPass
	summary := "Modern HTTP protocol is available"
	if resp.ProtoMajor < 2 {
		score, status, summary = 70, checks.StatusWarning, "HTTP/2 or HTTP/3 was not negotiated"
	}
	return checks.Finding{Name: "HTTP Version", Status: status, Score: score, Summary: summary, Details: map[string]string{"protocol": resp.Proto}}
}

func tlsFinding(resp *http.Response) checks.Finding {
	if resp.Request.URL.Scheme != "https" {
		return checks.Finding{Name: "TLS", Status: checks.StatusFail, Score: 0, Summary: "Website is not using HTTPS", Recommendations: []string{"Serve the site over HTTPS with a valid certificate"}}
	}
	if resp.TLS == nil || len(resp.TLS.PeerCertificates) == 0 {
		return checks.Finding{Name: "TLS", Status: checks.StatusWarning, Score: 65, Summary: "TLS details were not available"}
	}
	cert := resp.TLS.PeerCertificates[0]
	days := int(time.Until(cert.NotAfter).Hours() / 24)
	score := 100
	status := checks.StatusPass
	summary := fmt.Sprintf("Certificate is valid for %d more days", days)
	recs := []string{}
	if days < 0 {
		score, status, summary = 0, checks.StatusFail, "Certificate has expired"
		recs = append(recs, "Renew the TLS certificate immediately")
	} else if days < 30 {
		score, status = 70, checks.StatusWarning
		recs = append(recs, "Renew the TLS certificate before it expires")
	}
	details := map[string]string{
		"issuer":      cert.Issuer.CommonName,
		"expires":     cert.NotAfter.Format(time.RFC3339),
		"version":     tlsVersion(resp.TLS.Version),
		"cipher_suite": tls.CipherSuiteName(resp.TLS.CipherSuite),
	}
	return checks.Finding{Name: "TLS", Status: status, Score: score, Summary: summary, Details: details, Recommendations: recs}
}

func securityHeadersFinding(resp *http.Response) checks.Finding {
	required := map[string]string{
		"Strict-Transport-Security": "Enable HSTS to protect HTTPS sessions",
		"Content-Security-Policy":   "Add a Content-Security-Policy header",
		"X-Frame-Options":           "Add X-Frame-Options or frame-ancestors protection",
		"X-Content-Type-Options":    "Add X-Content-Type-Options: nosniff",
		"Referrer-Policy":           "Add a Referrer-Policy header",
		"Permissions-Policy":        "Add a Permissions-Policy header",
	}
	missing := []string{}
	recs := []string{}
	for header, rec := range required {
		if resp.Header.Get(header) == "" {
			missing = append(missing, header)
			recs = append(recs, rec)
		}
	}
	score := base.ClampScore(100 - len(missing)*12)
	status := base.StatusFromScore(score)
	summary := "Security headers are strong"
	if len(missing) > 0 {
		summary = "Missing security headers: " + strings.Join(missing, ", ")
	}
	return checks.Finding{Name: "Security Headers", Status: status, Score: score, Summary: summary, Recommendations: recs}
}

func compressionFinding(resp *http.Response) checks.Finding {
	encoding := resp.Header.Get("Content-Encoding")
	if encoding == "" {
		return checks.Finding{Name: "Compression", Status: checks.StatusWarning, Score: 70, Summary: "No compression encoding was reported", Recommendations: []string{"Enable gzip, Brotli, or zstd compression for text assets"}}
	}
	return checks.Finding{Name: "Compression", Status: checks.StatusPass, Score: 100, Summary: "Compression is enabled", Details: map[string]string{"encoding": encoding}}
}

func cachingFinding(resp *http.Response) checks.Finding {
	if resp.Header.Get("Cache-Control") == "" && resp.Header.Get("Expires") == "" {
		return checks.Finding{Name: "Caching", Status: checks.StatusWarning, Score: 70, Summary: "No explicit caching headers were found", Recommendations: []string{"Add Cache-Control policies for static and cacheable content"}}
	}
	return checks.Finding{Name: "Caching", Status: checks.StatusPass, Score: 95, Summary: "Caching headers are present"}
}

func cookieFinding(resp *http.Response) checks.Finding {
	cookies := resp.Cookies()
	if len(cookies) == 0 {
		return checks.Finding{Name: "Cookies", Status: checks.StatusInfo, Score: 100, Summary: "No cookies were set"}
	}
	weak := []string{}
	for _, cookie := range cookies {
		if !cookie.Secure || !cookie.HttpOnly {
			weak = append(weak, cookie.Name)
		}
	}
	if len(weak) > 0 {
		return checks.Finding{Name: "Cookies", Status: checks.StatusWarning, Score: 75, Summary: "Some cookies are missing Secure or HttpOnly flags", Details: map[string]string{"cookies": strings.Join(weak, ", ")}, Recommendations: []string{"Mark session cookies Secure, HttpOnly, and SameSite where appropriate"}}
	}
	return checks.Finding{Name: "Cookies", Status: checks.StatusPass, Score: 95, Summary: "Cookie security flags look healthy"}
}

func seoFinding(body string) checks.Finding {
	missing := []string{}
	if !hasTag(body, `(?i)<title[^>]*>[^<]+</title>`) {
		missing = append(missing, "title")
	}
	if !hasTag(body, `(?i)<meta\s+[^>]*name=["']description["'][^>]*>`) {
		missing = append(missing, "meta description")
	}
	if !hasTag(body, `(?i)<meta\s+[^>]*name=["']viewport["'][^>]*>`) {
		missing = append(missing, "viewport")
	}
	if !hasTag(body, `(?i)<link\s+[^>]*rel=["']canonical["'][^>]*>`) {
		missing = append(missing, "canonical")
	}
	score := base.ClampScore(100 - len(missing)*15)
	status := base.StatusFromScore(score)
	summary := "Core SEO tags are present"
	if len(missing) > 0 {
		summary = "Missing SEO elements: " + strings.Join(missing, ", ")
	}
	return checks.Finding{Name: "SEO Basics", Status: status, Score: score, Summary: summary}
}

func socialFinding(body string) checks.Finding {
	hasOpenGraph := hasTag(body, `(?i)<meta\s+[^>]*property=["']og:`)
	hasTwitter := hasTag(body, `(?i)<meta\s+[^>]*name=["']twitter:`)
	if hasOpenGraph && hasTwitter {
		return checks.Finding{Name: "Social Cards", Status: checks.StatusPass, Score: 100, Summary: "Open Graph and Twitter Card metadata are present"}
	}
	recs := []string{}
	if !hasOpenGraph {
		recs = append(recs, "Add Open Graph metadata for richer link previews")
	}
	if !hasTwitter {
		recs = append(recs, "Add Twitter Card metadata for richer link previews")
	}
	return checks.Finding{Name: "Social Cards", Status: checks.StatusWarning, Score: 75, Summary: "Social sharing metadata is incomplete", Recommendations: recs}
}

func accessibilityFinding(body string) checks.Finding {
	images := regexp.MustCompile(`(?i)<img\s+[^>]*>`).FindAllString(body, -1)
	missingAlt := 0
	for _, img := range images {
		if !regexp.MustCompile(`(?i)\salt\s*=`).MatchString(img) {
			missingAlt++
		}
	}
	if missingAlt > 0 {
		return checks.Finding{Name: "Accessibility Basics", Status: checks.StatusWarning, Score: 75, Summary: fmt.Sprintf("%d image tags are missing alt text", missingAlt), Recommendations: []string{"Add meaningful alt text or empty alt attributes for decorative images"}}
	}
	return checks.Finding{Name: "Accessibility Basics", Status: checks.StatusPass, Score: 95, Summary: "Basic image alt checks passed"}
}

func mixedContentFinding(pageURL *url.URL, body string) checks.Finding {
	if pageURL.Scheme != "https" {
		return checks.Finding{Name: "Mixed Content", Status: checks.StatusInfo, Score: 100, Summary: "Mixed content applies to HTTPS pages only"}
	}
	if strings.Contains(strings.ToLower(body), "http://") {
		return checks.Finding{Name: "Mixed Content", Status: checks.StatusWarning, Score: 70, Summary: "HTTP asset references were found on an HTTPS page", Recommendations: []string{"Load page assets over HTTPS"}}
	}
	return checks.Finding{Name: "Mixed Content", Status: checks.StatusPass, Score: 100, Summary: "No obvious mixed content references were found"}
}

func (c *Checker) robotsAndSitemap(ctx context.Context, pageURL *url.URL) (checks.Finding, checks.Finding) {
	robotsURL := pageURL.ResolveReference(&url.URL{Path: "/robots.txt"}).String()
	sitemapURL := pageURL.ResolveReference(&url.URL{Path: "/sitemap.xml"}).String()
	robots := c.probe(ctx, robotsURL)
	sitemap := c.probe(ctx, sitemapURL)
	robotsFinding := probeFinding("Robots", robots, "robots.txt is available", "robots.txt was not found", "Add a robots.txt file to guide crawlers")
	sitemapFinding := probeFinding("Sitemap", sitemap, "sitemap.xml is available", "sitemap.xml was not found", "Add a sitemap.xml file to improve crawler discovery")
	return robotsFinding, sitemapFinding
}

func (c *Checker) linkFinding(ctx context.Context, pageURL *url.URL, body string) checks.Finding {
	links := extractLinks(pageURL, body, 10)
	if len(links) == 0 {
		return checks.Finding{Name: "Broken Links", Status: checks.StatusInfo, Score: 100, Summary: "No crawlable links were found on the page"}
	}
	broken := []string{}
	for _, link := range links {
		probe := c.probe(ctx, link)
		if probe.err != nil || probe.status >= 400 {
			broken = append(broken, link)
		}
	}
	if len(broken) > 0 {
		return checks.Finding{Name: "Broken Links", Status: checks.StatusWarning, Score: 80, Summary: fmt.Sprintf("%d checked links appear unavailable", len(broken)), Details: map[string]string{"links": strings.Join(broken, ", ")}, Recommendations: []string{"Fix or remove broken internal links"}}
	}
	return checks.Finding{Name: "Broken Links", Status: checks.StatusPass, Score: 95, Summary: fmt.Sprintf("%d links checked successfully", len(links))}
}

type probeResult struct {
	status int
	err    error
}

func (c *Checker) probe(ctx context.Context, target string) probeResult {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, target, nil)
	if err != nil {
		return probeResult{err: err}
	}
	req.Header.Set("User-Agent", c.runtime.UserAgent)
	resp, err := c.client.Do(req)
	if err != nil && !errors.Is(err, context.Canceled) {
		return probeResult{err: err}
	}
	if resp == nil {
		return probeResult{err: err}
	}
	defer resp.Body.Close()
	return probeResult{status: resp.StatusCode}
}

func probeFinding(name string, probe probeResult, okSummary, missingSummary, recommendation string) checks.Finding {
	if probe.err == nil && probe.status > 0 && probe.status < 400 {
		return checks.Finding{Name: name, Status: checks.StatusPass, Score: 95, Summary: okSummary}
	}
	return checks.Finding{Name: name, Status: checks.StatusWarning, Score: 75, Summary: missingSummary, Recommendations: []string{recommendation}}
}

func score(findings []checks.Finding) int {
	if len(findings) == 0 {
		return 0
	}
	total := 0
	for _, finding := range findings {
		total += finding.Score
	}
	return base.ClampScore(total / len(findings))
}

func recommendations(findings []checks.Finding) []string {
	seen := map[string]bool{}
	recs := []string{}
	for _, finding := range findings {
		for _, rec := range finding.Recommendations {
			if !seen[rec] {
				seen[rec] = true
				recs = append(recs, rec)
			}
		}
	}
	return recs
}

func normalizeURL(raw string) string {
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		return raw
	}
	return "https://" + raw
}

func hasTag(body, pattern string) bool {
	return regexp.MustCompile(pattern).MatchString(body)
}

func extractLinks(baseURL *url.URL, body string, limit int) []string {
	matches := regexp.MustCompile(`(?i)<a\s+[^>]*href=["']([^"']+)["']`).FindAllStringSubmatch(body, -1)
	seen := map[string]bool{}
	links := []string{}
	for _, match := range matches {
		if len(match) < 2 || strings.HasPrefix(match[1], "#") || strings.HasPrefix(strings.ToLower(match[1]), "mailto:") || strings.HasPrefix(strings.ToLower(match[1]), "tel:") {
			continue
		}
		linkURL, err := url.Parse(htmlUnescape(match[1]))
		if err != nil {
			continue
		}
		resolved := baseURL.ResolveReference(linkURL)
		if resolved.Host != baseURL.Host {
			continue
		}
		value := resolved.String()
		if !seen[value] {
			seen[value] = true
			links = append(links, value)
		}
		if len(links) >= limit {
			break
		}
	}
	return links
}

func htmlUnescape(value string) string {
	replacer := strings.NewReplacer("&amp;", "&", "&quot;", `"`, "&#39;", "'", "&lt;", "<", "&gt;", ">")
	return replacer.Replace(value)
}

func tlsVersion(version uint16) string {
	switch version {
	case tls.VersionTLS10:
		return "TLS 1.0"
	case tls.VersionTLS11:
		return "TLS 1.1"
	case tls.VersionTLS12:
		return "TLS 1.2"
	case tls.VersionTLS13:
		return "TLS 1.3"
	default:
		return "unknown"
	}
}
