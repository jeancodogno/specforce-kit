---
slug: 20261130-1409-lean-constitution-and-modules
lens: Balanced full-stack
---

# Implementation Roadmap: Lean Constitution and Modules

## 1. Execution Strategy
- The decision filter is the same four questions in every blueprint and in the archive instructions; tests assert one shared marker phrase, `decision filter`, so wording can evolve without breaking every assertion.
- The working tree already holds uncommitted blueprint changes from the archived `constitution-guided-authoring` spec; edit on top of them, never revert them.

## 2. Tasks

### Phase 1: Delta check rejects new use-case blocks

- [x] T1.1: Create delta parser tests for use-case additions [RED]

  **Target:** `src/internal/spec/delta_test.go`

  **Context:** [US-4] c, d

  **Acceptance Check:**
  `cd src && go test ./internal/spec/ -run 'TestParseDelta' ` fails only on the new case where an ADDED `###` use-case block with a provisional key is expected to produce a problem.

---

- [x] T1.2: Modify the delta parser to reject added use-case blocks

  **Target:** `src/internal/spec/delta.go`

  **Context:** [US-4] c, d

  **Constraints:**
  - MODIFIED and REMOVED use-case items must keep passing, per the design contract for `specforce spec delta check`; otherwise legacy modules break.

  **Acceptance Check:**
  `cd src && go test ./internal/spec/` passes.

### Phase 2: Blueprints keep only project decisions

- [x] T2.1: Create blueprint assertions for the decision filter, opt-in blocks and lean module [RED]

  **Target:** `src/internal/constitution/registry_test.go`

  **Context:** [US-1] a, c · [US-2] a, b, c · [US-3] a · [US-4] a, b

  **Acceptance Check:**
  `cd src && go test ./internal/constitution/` fails on the new assertions only.

---

- [x] T2.2: Modify the principles, architecture and ui-ux blueprints to apply the decision filter

  **Target:** `src/internal/agent/artifacts/constitution/principles.yaml`, `src/internal/agent/artifacts/constitution/architecture.yaml`, `src/internal/agent/artifacts/constitution/ui-ux.yaml`

  **Context:** [US-1] a, b, c · [US-2] a, b, c, d

  **Constraints:**
  - ui-ux keeps every canonical section heading in order; the existing registry test pins them.

  **Acceptance Check:**
  `cd src && go test ./internal/constitution/ -run 'Principles|Architecture|UIUX|Blueprint'` passes for these three blueprints.

---

- [x] T2.3: Modify the engineering, security and governance blueprints to make generic blocks opt-in

  **Target:** `src/internal/agent/artifacts/constitution/engineering.yaml`, `src/internal/agent/artifacts/constitution/security.yaml`, `src/internal/agent/artifacts/constitution/governance.yaml`

  **Context:** [US-1] a, b, c · [US-3] a, b, c

  **Acceptance Check:**
  `cd src && go test ./internal/constitution/` passes except module assertions.

---

- [x] T2.4: Modify the module blueprint to the lean five-section shape

  **Target:** `src/internal/agent/artifacts/constitution/module.yaml`

  **Context:** [US-1] c · [US-4] a, b

  **Acceptance Check:**
  `cd src && go test ./internal/constitution/` passes.

### Phase 3: Skills and archive prefer no change and prune

- [x] T3.1: Create kit behavior assertions for opt-in, rule-only deltas and the pruning archive [RED]

  **Target:** `src/internal/agent/kit_behavior_test.go`

  **Context:** [US-3] a · [US-4] c · [US-5] a, b, c, d, e · [US-6] a, b

  **Acceptance Check:**
  `cd src && go test ./internal/agent/` fails on the new assertions only.

---

- [x] T3.2: Modify the constitution and spec skills for opt-in blocks and rule-only deltas

  **Target:** `src/internal/agent/kit/skills/spf-constitution/SKILL.yaml`, `src/internal/agent/kit/skills/spf-spec/SKILL.yaml`

  **Context:** [US-2] d · [US-3] a, b, c · [US-4] c, d

  **Acceptance Check:**
  `cd src && go test ./internal/agent/ -run 'Constitution|Spec'` passes.

---

- [x] T3.3: Modify the archive instructions for the pruning archive

  **Target:** `src/internal/agent/kit/instructions/archive.md`

  **Context:** [US-1] a · [US-5] a, b, c, d, e · [US-6] a, b

  **Constraints:**
  - Keep the existing refusal, QA, delta and summary-link rules intact; existing mutation tests in `kit_behavior_test.go` guard them.

  **Acceptance Check:**
  `cd src && go test ./internal/agent/` passes.

### Phase 4: Documentation describes lean documents

- [x] T4.1: Modify the artifacts guides in three languages

  **Target:** `docs/en/artifacts.md`, `docs/es/artifacts.md`, `docs/pt/artifacts.md`

  **Context:** [US-1] a · [US-3] a · [US-4] a · [US-5] c

  **Acceptance Check:**
  `grep -l 'Pitfalls' docs/en/artifacts.md docs/es/artifacts.md docs/pt/artifacts.md | wc -l` prints `3`.

## 3. Black-box Scenarios

- **S1:** Module blueprint serves the lean shape

  **Context:** [US-4]

  **Command:** `specforce constitution artifact module --json | grep -c 'GIVEN'`

  **Expected:** prints `0`.

- **S2:** Delta adding a use case is invalid

  **Context:** [US-4]

  **Command:** `cd src && go test ./internal/spec/ -run 'TestParseDelta' -v`

  **Expected:** the use-case addition case passes and reports the "new use-case blocks are not accepted" problem.

- **S3:** Archive instructions default to no change

  **Context:** [US-5]

  **Command:** `specforce archive instructions | grep -c 'None required'`

  **Expected:** prints at least `2`.
