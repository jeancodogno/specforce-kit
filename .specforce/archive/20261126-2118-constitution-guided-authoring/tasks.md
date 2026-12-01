---
slug: 20261126-2118-constitution-guided-authoring
lens: Balanced full-stack
---

# Implementation Roadmap: Constitution Guided Authoring

## 1. Execution Strategy
- Document contracts (not-applicable stub, Open Decisions, the UI/UX shape) are fixed in design §2. CLI fields are in design §3. Agent instruction rules are in design §4. Tasks point to these sections and do not restate them.
- Agent-facing content is validated by Go tests in `src/internal/agent` and `src/internal/constitution`, following the existing `kit_behavior_test.go` pattern (section and phrase checks).

## 2. Tasks

### Phase 1: Status reports not-applicable documents

- [x] T1.1: Create status tests for not-applicable stubs [RED]

  **Target:** `src/internal/constitution/status_test.go`

  **Context:** [US-8] a, b · [US-2] b · [US-9] a

  **Constraints:**
  - Cover a stub without `reason`, which must not count as not applicable (design §2.1). Otherwise an unexplained skip passes as resolved.

  **Acceptance Check:**
  `go test ./src/internal/constitution/ -run TestGetStatus` fails on the missing `NotApplicable`/`Reason` fields.

---

- [x] T1.2: Modify GetStatus to read the applicability frontmatter

  **Target:** `src/internal/constitution/status.go`

  **Context:** [US-8] a, b · [US-2] b · [US-9] a

  **Constraints:**
  - Keep the parser inside the `constitution` package, per the design inventory entry for `status.go`. Importing `spec` would create a cross-domain dependency.
  - Read only the leading frontmatter block. Reading whole large documents slows status for no gain.

  **Acceptance Check:**
  `go test ./src/internal/constitution/` passes.

### Phase 2: Status view shows three states

- [x] T2.1: Create render test for the not-applicable state [RED]

  **Target:** `src/internal/tui/constitution_test.go`

  **Context:** [US-8] a

  **Acceptance Check:**
  `go test ./src/internal/tui/ -run TestRenderConstitutionStatus` fails because the output lacks `n/a: <reason>`.

---

- [x] T2.2: Modify RenderConstitutionStatus to render present, not applicable and missing

  **Target:** `src/internal/tui/constitution.go`

  **Context:** [US-8] a, b

  **Acceptance Check:**
  `go test ./src/internal/tui/` passes.

### Phase 3: Constitution blueprints guide instead of invent

- [x] T3.1: Create blueprint content tests for the six core artifacts [RED]

  **Target:** `src/internal/constitution/registry_test.go`

  **Context:** [US-1] a, b, c · [US-3] a, b · [US-5] a, b, c, d · [US-6] a, b

  **Constraints:**
  - Assert, for every core artifact:
    - the instruction has a `## Scan Checklist`;
    - the guide-don't-invent rule and the Open Decisions rule are present;
    - the anti-generic writing rule is present;
    - the old "replace all sections with concrete project decisions" opener is gone;
    - none of the banned examples remain (Vue 3, PHP, Industrial Mission Control, Editorial Luxury).
  - For `ui-ux`, assert:
    - the template has the design §2.3 canonical headings in order, followed by the extra sections;
    - the frontmatter has the token keys and `surface`;
    - the instruction carries the US-3.b checklist items and the banned-pattern list.
  - Match stable phrases, not whole paragraphs. Brittle full-text matches break on every wording fix.

  **Acceptance Check:**
  `go test ./src/internal/constitution/ -run TestBlueprintContent` fails for all six artifacts.

---

- [x] T3.2: Modify the UI/UX blueprint to the DESIGN.md-compatible template

  **Target:** `src/internal/agent/artifacts/constitution/ui-ux.yaml`

  **Context:** [US-5] a, b, c, d · [US-6] a · [US-3] b · [US-1] a, b, c

  **Constraints:**
  - The contrast check warns and suggests but never replaces the owner's value (design §4.2). Silent correction is invention.

  **Acceptance Check:**
  `go test ./src/internal/constitution/ -run 'TestBlueprintContent/ui-ux'` passes.

---

- [x] T3.3: Modify the principles, architecture and security blueprints

  **Target:** `src/internal/agent/artifacts/constitution/principles.yaml`, `src/internal/agent/artifacts/constitution/architecture.yaml`, `src/internal/agent/artifacts/constitution/security.yaml`

  **Context:** [US-1] a, b, c · [US-3] a · [US-6] b

  **Parallel With:** T3.4

  **Constraints:**
  - The architecture macro-flow must stop prescribing Frontend → API Gateway → DB. CLI and library projects copy it verbatim.

  **Acceptance Check:**
  `go test ./src/internal/constitution/ -run 'TestBlueprintContent/(principles|architecture|security)'` passes.

---

- [x] T3.4: Modify the engineering and governance blueprints

  **Target:** `src/internal/agent/artifacts/constitution/engineering.yaml`, `src/internal/agent/artifacts/constitution/governance.yaml`

  **Context:** [US-1] a, b, c · [US-3] a · [US-6] b

  **Parallel With:** T3.3

  **Acceptance Check:**
  `go test ./src/internal/constitution/ -run 'TestBlueprintContent/(engineering|governance)'` passes.

### Phase 4: Skills run the guided flow and the N/A guard

- [x] T4.1: Create skill behavior tests for the constitution flow and the N/A guard [RED]

  **Target:** `src/internal/agent/kit_behavior_test.go`

  **Context:** [US-2] a, c · [US-3] a, c, d · [US-4] a, b · [US-7] a · [US-9] b

  **Constraints:**
  - Assert the single-interaction rule and the "do NOT leave any empty templates" rule are gone from `spf-constitution`. Both force invention (design §4.1).
  - Add a mutation case to `TestBehaviorMutationsAreDetected` for each new check, per the file's existing pattern. A check that never fails proves nothing.

  **Acceptance Check:**
  `go test ./src/internal/agent/ -run 'TestConstitutionBehavior|TestNotApplicableGuard'` fails.

---

- [x] T4.2: Modify the spf.constitution skill to the guided flow

  **Target:** `src/internal/agent/kit/skills/spf-constitution/SKILL.yaml`

  **Context:** [US-1] a, b, c, d · [US-2] a, c · [US-3] a, c, d · [US-4] a, b · [US-9] b

  **Acceptance Check:**
  `go test ./src/internal/agent/ -run TestConstitutionBehavior` passes.

---

- [x] T4.3: Modify spf.spec and spf.implement to halt on a not-applicable domain

  **Target:** `src/internal/agent/kit/skills/spf-spec/SKILL.yaml`, `src/internal/agent/kit/skills/spf-implement/SKILL.yaml`

  **Context:** [US-7] a

  **Acceptance Check:**
  `go test ./src/internal/agent/ -run TestNotApplicableGuard` passes.

### Phase 5: User docs describe the new constitution flow

- [x] T5.1: Modify the artifacts guide in the three languages

  **Target:** `docs/en/artifacts.md`, `docs/pt/artifacts.md`, `docs/es/artifacts.md`

  **Context:** [US-2] b · [US-3] a · [US-5] a

  **Acceptance Check:**
  `grep -c "not applicable\|não se aplica\|no aplica" docs/en/artifacts.md docs/pt/artifacts.md docs/es/artifacts.md` reports at least 1 per file.

## 3. Black-box Scenarios

- **S1:** Not-applicable UI/UX counts as resolved

  **Context:** [US-8], [US-2]

  **Command:** `d=$(mktemp -d) && mkdir -p $d/.specforce/docs && printf -- '---\nstatus: not_applicable\nreason: Backend-only API.\n---\n# UI/UX\n' > $d/.specforce/docs/ui-ux.md && cd $d && HOME=$d specforce constitution status --json`

  **Expected:** The `ui-ux` entry has `"not_applicable": true` and `"reason": "Backend-only API."`, and `found` is 1.

- **S2:** Stub without a reason is not resolved

  **Context:** [US-8]

  **Command:** `d=$(mktemp -d) && mkdir -p $d/.specforce/docs && printf -- '---\nstatus: not_applicable\n---\n# UI/UX\n' > $d/.specforce/docs/ui-ux.md && cd $d && HOME=$d specforce constitution status --json`

  **Expected:** The `ui-ux` entry has `"not_applicable": false`, and the top-level `not_applicable` count is 0.

- **S3:** Old-format document stays valid

  **Context:** [US-9]

  **Command:** `cd "$(git rev-parse --show-toplevel)" && HOME=$(mktemp -d) specforce constitution status --json`

  **Expected:** Every existing `.specforce/docs/*.md` of this repo reports `"exists": true` and `"not_applicable": false`.

- **S4:** UI/UX blueprint follows DESIGN.md order

  **Context:** [US-5]

  **Command:** `specforce constitution artifact ui-ux --json | jq -r .template | grep '^## ' | head -10`

  **Expected:** Overview, Colors, Typography, Layout, Elevation & Depth, Shapes, Motion, Voice & Content Strategy, Components, Do's and Don'ts, in this order.

## 4. Pre-emptive Mitigations
- **Risk:** Installed skill copies (`.claude/skills`, `.agents/skills`) still hold the old text after the kit changes. -> **Mitigation:** The release notes for this change tell users to run the Specforce update/install so the regenerated skills are written.
