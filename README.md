# DevDoctor

DevDoctor is an enterprise-grade CLI toolkit for developer diagnostics.

Tagline: **The Swiss Army Knife for Developers**

The first release focuses on a production-ready website analyzer with the command structure, output engine, configuration, and extension points needed for the broader roadmap.

## Install

```bash
go install github.com/giftbalogun/devdoctor/cmd/devdoctor@latest
```

## Usage

```bash
devdoctor website https://example.com
devdoctor website https://example.com --json
devdoctor website https://example.com --markdown --output report.md
devdoctor website https://example.com --html --output report.html
devdoctor doctor
devdoctor version
```

## Global Flags

```text
--json
--markdown
--html
--output
--quiet
--verbose
--timeout
--threads
--proxy
--user-agent
--config
--follow-redirects
--color
--no-color
```

## Website Checks

The website module analyzes:

- Availability and response status
- Response time
- HTTP protocol version
- TLS certificate, version, and cipher suite
- Security headers
- Compression
- Caching
- Cookies
- SEO basics
- Open Graph and Twitter Card metadata
- Accessibility image alt basics
- robots.txt
- sitemap.xml
- Mixed content
- Internal broken links

## Configuration

DevDoctor reads YAML configuration from `~/.devdoctor/config.yaml`, the current directory, or a custom path with `--config`.

See [config/config.example.yaml](config/config.example.yaml).

## Development

```bash
go mod tidy
go test ./...
go build -o bin/devdoctor ./cmd/devdoctor
```

## Project Layout

```text
cmd/              executable entrypoint
internal/         application, CLI, checker implementations, output, config
pkg/              public checker contracts
plugins/          future plugin SDK surface
checks/           external check assets and definitions
report/           report templates and artifacts
output/           output fixtures
assets/           static assets
config/           sample configuration
examples/         usage examples
scripts/          release and development scripts
docs/             architecture and guides
tests/            integration and acceptance tests
```
