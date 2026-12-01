---
slug: 20261130-1453-constitution-lean-review
lens: Balanced full-stack
---

# Implementation Roadmap: Constitution Lean Review

## 1. Execution Strategy
- Builds on the unarchived `lean-constitution-and-modules` changes already in the working tree; the shared marker phrase `decision filter` stays, and the two new rules are asserted by the phrases `one owning document` and `not built yet`.
- All behavior is prose served by the embedded kit; tests assert presence and absence of phrases in the served blueprints and skill.

## 2. Tasks

### Phase 1: Blueprints forbid duplication, premature detail and copied configuration

- [x] T1.1: Create blueprint assertions for the two new filter rules, gate-only coding standards and the token-only agent guide [RED]

  **Target:** `src/internal/constitution/registry_test.go`

  **Context:** [US-1] a, b · [US-2] a, b

  **Acceptance Check:**
  `cd src && go test ./internal/constitution/` fails only on the new assertions.

---

- [x] T1.2: Modify the six core blueprints and the module blueprint to add the one-owner and not-built-yet rules

  **Target:** `src/internal/agent/artifacts/constitution/` (principles, architecture, ui-ux, engineering, security, governance, module YAML files)

  **Context:** [US-1] a, b · [US-2] a, b

  **Constraints:**
  - The engineering Coding Standards section must no longer ask to record what the configuration enforces; the existing `kit_manifests_test.go` engineering assertions guard the opt-in block and must keep passing.
  - ui-ux canonical section headings stay unchanged; only the Agent Prompt Guide guidance changes.

  **Acceptance Check:**
  `cd src && go test ./internal/constitution/ ./internal/agent/` passes.

### Phase 2: Constitution flow offers a governed lean review

- [x] T2.1: Create kit behavior assertions for the lean review mode [RED]

  **Target:** `src/internal/agent/kit_behavior_test.go`

  **Context:** [US-3] a, b, c, d, e, f, g · [US-4] a, b, c

  **Acceptance Check:**
  `cd src && go test ./internal/agent/` fails only on the new lean review assertions.

---

- [x] T2.2: Modify the constitution skill to add the lean review mode

  **Target:** `src/internal/agent/kit/skills/spf-constitution/SKILL.yaml`

  **Context:** [US-3] a, b, c, d, e, f, g · [US-4] a, b, c

  **Constraints:**
  - Active-delta detection must use the existing `specforce spec list` and `specforce spec delta check <slug> --json` outputs, not a new command; a new command is out of scope.
  - Legacy module migration wording must match the archive's lazy migration rule so both flows produce the same lean shape.

  **Acceptance Check:**
  `cd src && go test ./internal/agent/` passes.

---

- [x] T2.3: Modify the artifacts guides in three languages to describe lean review and the two new filter rules

  **Target:** `docs/en/artifacts.md`, `docs/es/artifacts.md`, `docs/pt/artifacts.md`

  **Context:** [US-1] a, b · [US-3] a

  **Acceptance Check:**
  `grep -il 'lean review' docs/en/artifacts.md docs/es/artifacts.md docs/pt/artifacts.md | wc -l` prints `3`.

## 3. Black-box Scenarios

- **S1:** Engineering blueprint no longer copies configuration

  **Context:** [US-2]

  **Command:** `specforce constitution artifact engineering --json | grep -c 'Record what the config enforces'`

  **Expected:** prints `0`.

- **S2:** Constitution skill exposes lean review

  **Context:** [US-3]

  **Command:** `cd src && go test ./internal/agent/ -run LeanReview -v`

  **Expected:** the lean review tests pass.
