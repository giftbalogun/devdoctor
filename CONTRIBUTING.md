# Contributing

Thanks for helping build DevDoctor.

Before opening a pull request:

```bash
go test ./...
golangci-lint run
```

Keep diagnostics deterministic, testable, and scoped. Prefer mock servers and local fixtures over live internet dependencies in tests.
