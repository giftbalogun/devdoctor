# Plugin Guide

The plugin commands are reserved for the future SDK:

```bash
devdoctor plugin install
devdoctor plugin remove
devdoctor plugin update
devdoctor plugin list
```

Plugins should expose checker factories compatible with `pkg/checks.Checker`. This keeps plugins independent from command parsing and report rendering.
