# Developer Guide

## Add A Checker

1. Create a package under `internal/checks/<name>`.
2. Embed `internal/checks.BaseChecker`.
3. Implement `Run`, `Name`, `Description`, and `Category`.
4. Register the factory in `internal/app/registry.go`.
5. Add a command in `internal/cli`.
6. Add tests with local mock servers or fixtures.

## Scoring

Scores are integers from 0 to 100:

- `PASS`: 90-100
- `WARNING`: 70-89
- `FAIL`: 0-69
- `INFO`: informational findings that should not imply failure by themselves

## Reports

Use `internal/output.Write` for all command output so CLI behavior remains consistent across formats.
