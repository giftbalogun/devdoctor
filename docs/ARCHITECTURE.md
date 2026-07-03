# Architecture

DevDoctor uses a clean architecture style:

- `cmd/devdoctor` owns process startup.
- `internal/cli` maps commands and flags to application behavior.
- `internal/app` owns checker registration.
- `pkg/checks` defines the public checker contract.
- `internal/checks/*` contains concrete diagnostics.
- `internal/output` renders terminal, JSON, Markdown, HTML, and CSV reports.
- `internal/config` loads YAML, JSON, or TOML-compatible configuration through Viper.

Each module implements the checker contract:

```go
Run()
Name()
Description()
Category()
Score()
Recommendations()
JSON()
Markdown()
HTML()
```

The registry keeps modules discoverable without coupling the CLI to concrete implementations. Future plugin loading should register factories that produce the same `checks.Checker` interface.
