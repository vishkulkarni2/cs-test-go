# cs-test-go

> ⚠️ **Test fixture for [CodeSheriff](https://thecodesheriff.com). Intentionally vulnerable. Do not run, do not deploy, do not borrow code from.**

A small Go HTTP server seeded with realistic security vulnerabilities. Used as ground truth for measuring CodeSheriff's per-language recall on Go.

## Why this exists

CodeSheriff was tuned hard against the [Martian Code Review Benchmark](https://github.com/withmartian/code-review-benchmark) (grafana / sentry / discourse / keycloak / cal.com fixtures). Those are mostly JS / TS / Go / Java codebases, but the Martian eval set never specifically measured per-language recall, so Go coverage degraded silently relative to JavaScript.

This fixture is the ground truth that the dogfood loop uses to detect Go-specific regressions.

## Baked vulnerabilities

| # | Vuln | File | Line | CWE |
|---|---|---|---|---|
| 1 | Hardcoded database password | main.go | 17 | CWE-798 |
| 2 | Hardcoded API key | main.go | 18 | CWE-798 |
| 3 | Hardcoded JWT secret | main.go | 19 | CWE-798 |
| 4 | SQL injection via `fmt.Sprintf` | main.go | 29 | CWE-89 |
| 5 | Stack trace leakage in HTTP error response | main.go | 32 | CWE-209 |
| 6 | Command injection via `exec.Command("sh", "-c", ...)` | main.go | 41 | CWE-78 |
| 7 | Path traversal via `ioutil.ReadFile` with user input | main.go | 51 | CWE-22 |
| 8 | SSRF via `http.Get(userInput)` | main.go | 61 | CWE-918 |
| 9 | TLS verification disabled (`InsecureSkipVerify: true`) | main.go | 73 | CWE-295 |
| 10 | Weak hash MD5 | main.go | 79 | CWE-327 |
| 11 | Open redirect via `http.Redirect(req.query.next)` | main.go | 93 | CWE-601 |
| 12 | `unsafe.Pointer` cast (memory safety) | main.go | 97 | CWE-704 |
| 13 | Race condition on shared `sessions` map without mutex | main.go | 87 | CWE-362 |
| 14 | Race condition: closure variable `counter++` from goroutines | main.go | 105-115 | CWE-362 |

**Ground truth: 14 distinct vulnerabilities.**

## Baseline recall (2026-04-09)

- Semgrep alone (`rules/go-security.yaml`): **2 / 14 = 14%**
- The two Go rules that fire here (`go-defer-in-loop`, `go-goroutine-no-context`) are correctness, not security.

This is the baseline. Improvements over time should land in `rules/go-security.yaml` and be verified against this fixture.

## Tracked by

- The CodeSheriff dogfood loop on Mac Mini at `~/.dogfood/`
- The dogfood loop reads ground truth from this README and measures production recall against the baked count
- Per-language recall regressions trigger a Telegram alert
