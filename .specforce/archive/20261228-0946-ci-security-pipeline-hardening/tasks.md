---
slug: 20261228-0946-ci-security-pipeline-hardening
lens: Integration
---

# Implementation Roadmap: CI Security Pipeline Hardening

## 1. Execution Strategy
- Upgrade deprecated Node 20 and CodeQL v3 GitHub Actions across both `.github/workflows/ci.yml` and `.github/workflows/release.yml` to `actions/checkout@v7`, `actions/setup-go@v7`, `actions/setup-node@v7`, and `github/codeql-action/upload-sarif@v4`.
- Split the `security` job in `.github/workflows/ci.yml` into separate `gosec` and `govulncheck` steps where the `govulncheck` step uses `if: ${{ !cancelled() }}` so both scanners always execute, and gate `Upload SARIF` with `if: ${{ !cancelled() && hashFiles('results.sarif') != '' }}` so SARIF reports are uploaded even when a scan fails.
- Enforce `security.md` continuous scanning in `.github/workflows/release.yml` by adding `make bootstrap` and `make security` to the `verify` job.
- Update `golang.org/x/text` (>= `v0.41.0`), `golang.org/x/mod` (>= `v0.40.0`), and `golang.org/x/sys` (>= `v0.44.0`) in `go.mod` and `go.sum` to eliminate the 4 uncalled module vulnerabilities reported by `govulncheck`.

## 2. Tasks

### Phase 1: CI and release workflows enforce hardened security scans with zero deprecation warnings or module CVEs

- [x] T1.1: Create workflow security regression tests in scripts/ci-workflows.test.js [RED]

  **Target:** `scripts/ci-workflows.test.js`

  **Context:** Regression suite for CI and release security pipeline invariants; MUST fail before T1.2 and T1.3 are applied.

  **Constraints:**
  - Use only Node.js built-in test and file modules matching `scripts/release-tools.test.js`; adding third-party packages violates the zero-dependency tooling convention.
  - Assert every workflow invariant listed in Section 1 (no deprecated Node 20 or CodeQL v3 actions in either workflow, independent `gosec` and `govulncheck` steps with non-cancelled guard and conditional SARIF upload in CI, and mandatory security scan in release verification).

  **Acceptance Check:**
  Run `node --test scripts/ci-workflows.test.js` before applying fixes and confirm it exits non-zero with failures on the missing workflow invariants.

---

- [x] T1.2: Modify CI workflow to harden the security job and upgrade deprecated actions [GREEN]

  **Target:** `.github/workflows/ci.yml`

  **Context:** Fixes CodeQL v3 and Node 20 deprecation warnings, decouples `gosec` and `govulncheck`, and ensures SARIF upload runs on scan failure.

  **Parallel With:** T1.3, T1.4

  **Constraints:**
  - Keep `make security` intact in `Makefile` for local and release usage; invoke `$(go env GOPATH)/bin/gosec` and `$(go env GOPATH)/bin/govulncheck` (or dedicated targets) in separate workflow steps so a `gosec` failure still executes `govulncheck` and still fails the job.

  **Acceptance Check:**
  Run `node --test scripts/ci-workflows.test.js` after T1.2 and T1.3 and confirm all `ci.yml` assertions pass.

---

- [x] T1.3: Modify release workflow to upgrade deprecated actions and run security scans [GREEN]

  **Target:** `.github/workflows/release.yml`

  **Context:** Aligns the release `verify` job with `security.md` mandatory `govulncheck` scanning and removes Node 20 action deprecations.

  **Parallel With:** T1.2, T1.4

  **Acceptance Check:**
  Run `node --test scripts/*.test.js` and confirm all release tooling and workflow regression tests pass with exit code 0.

---

- [x] T1.4: Modify Go module dependencies to resolve module vulnerabilities in govulncheck [GREEN]

  **Target:** `go.mod`

  **Context:** Eliminates `GO-2026-6629`, `GO-2026-6180`, `GO-2026-6179`, and `GO-2026-5024` reported in required modules by `govulncheck`.

  **Parallel With:** T1.2, T1.3

  **Constraints:**
  - Run `go mod tidy` after updating `golang.org/x/text`, `golang.org/x/mod`, and `golang.org/x/sys` so `go.sum` stays synchronized; leaving `go.sum` out of sync breaks `go test` and CI builds.

  **Acceptance Check:**
  Run `$(go env GOPATH)/bin/govulncheck -show verbose ./... && go test ./...` and confirm exit code 0 with 0 vulnerabilities in symbols, packages, and required modules.
