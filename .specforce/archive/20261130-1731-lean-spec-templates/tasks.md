---
slug: 20261130-1731-lean-spec-templates
lens: Balanced full-stack
---

# Implementation Roadmap: Lean Spec Templates

## 1. Execution Strategy
- Templates are prose served by the embedded kit; tests assert presence and absence of phrases in the served spec artifacts.
- Parser reading of State lines and the Pre-emptive Mitigations section stays untouched; only the failed checkbox mark is new code.

## 2. Tasks

### Phase 1: Failed checklist tasks stay failed

- [x] T1.1: Create tests for the failed checkbox mark [RED]

  **Target:** `src/internal/spec/service_test.go`

  **Context:** [US-5] a, b, c

  **Acceptance Check:**
  `cd src && go test ./internal/spec/ -run Failed` fails only on the new failed-mark cases.

---

- [x] T1.2: Modify the task update and status parsing to write and read the `[!]` mark

  **Target:** `src/internal/spec/tasks.go`, `src/internal/spec/implementation.go`

  **Context:** [US-5] a, b, c

  **Constraints:**
  - Every regex that matches a checklist header (`[ xX/]`) must accept `!`, otherwise a failed task stops being found and later updates error out.

  **Acceptance Check:**
  `cd src && go test ./internal/spec/ ./internal/cli/` passes.

### Phase 2: Templates give each fact one owner

- [x] T2.1: Create spec template assertions for the lean design, roadmap and bug templates [RED]

  **Target:** `src/internal/spec/registry_test.go`

  **Context:** [US-1] a, b, c · [US-2] a, b, c, d · [US-3] a, b, c · [US-4] a, b, c, d

  **Acceptance Check:**
  `cd src && go test ./internal/spec/ -run Registry` fails only on the new template assertions.

---

- [x] T2.2: Modify the design and tasks templates to drop duplicated and generic sections

  **Target:** `src/internal/agent/artifacts/spec/design.yaml`, `src/internal/agent/artifacts/spec/tasks.yaml`

  **Context:** [US-1] a, b, c · [US-2] a, b, c, d · [US-3] a, b, c, d

  **Constraints:**
  - The tasks instruction must still describe the `[!]` failed mark next to the other checkbox marks, since the State line no longer carries failure.

  **Acceptance Check:**
  `cd src && go test ./internal/spec/ ./internal/agent/` passes.

---

- [x] T2.3: Modify the bug requirements and bug design templates to the lean shape

  **Target:** `src/internal/agent/artifacts/spec/bug-requirements.yaml`, `src/internal/agent/artifacts/spec/bug-design.yaml`

  **Context:** [US-4] a, b, c, d

  **Constraints:**
  - The rule to halt or recommend discovery when the root cause is not established must stay; `bug_status_deep_test.go` and kit tests may guard it.

  **Acceptance Check:**
  `cd src && go test ./internal/spec/ ./internal/agent/` passes.

---

- [x] T2.4: Modify the artifacts guides in three languages for the bug sections and the failed mark

  **Target:** `docs/en/artifacts.md`, `docs/es/artifacts.md`, `docs/pt/artifacts.md`

  **Context:** [US-4] a, d · [US-5] a

  **Acceptance Check:**
  `grep -l '\[!\]' docs/en/artifacts.md docs/es/artifacts.md docs/pt/artifacts.md | wc -l` prints `3`.

## 3. Black-box Scenarios

- **S1:** Failed task stays failed in a checklist roadmap

  **Context:** [US-5]

  **Command:** `cd src && go test ./internal/spec/ -run Failed -v`

  **Expected:** the failed-mark tests pass, including a round trip from failed back to finished.

- **S2:** New roadmap template has no mitigations or State line

  **Context:** [US-3]

  **Command:** `specforce spec artifact tasks --json | grep -c 'Pre-emptive Mitigations'`

  **Expected:** prints `0`.

- **S3:** Bug design template has no code snippet

  **Context:** [US-4]

  **Command:** `specforce spec artifact bug-design --json | grep -c 'Proposed Fix'`

  **Expected:** prints `0`.
