---
prefix: CONST
---

# Module: Constitution & Living Specs

## 1. Domain Scope
Manages the project's foundational guidelines, core architectural documents (`.specforce/docs/`), and domain-specific living specifications (`.specforce/docs/modules/`).

## 2. Business Rules & Invariants
- `[BR-CONST-01]` All core constitution documents MUST reside in `.specforce/docs/` (`principles.md`, `architecture.md`, `ui-ux.md`, `security.md`, `engineering.md`, `governance.md`).
- `[BR-CONST-02]` Domain-specific module living specifications MUST reside in `.specforce/docs/modules/<slug>.md`.
- `[BR-CONST-03]` The Memorial subsystem is decommissioned. Historical lessons and as-built business rules MUST be consolidated directly into the respective domain module living spec during archival.
- `[BR-CONST-04]` Modules MUST NOT be dumped in bulk into global prompt context; they must be lazy-loaded on demand when domain affinity is detected.
- `[BR-CONST-05]` Every module living spec declares a unique uppercase `prefix` in its frontmatter; each business rule is a block identified as `BR-<PREFIX>-<NN>` and each use case a block headed `US-<PREFIX>-<NN>`, so any block can be referenced unambiguously by deltas. Modules without a prefix are ignored until they first receive a delta, at which point they are migrated with a user-confirmed prefix.
- `[BR-CONST-06]` A core constitution document MAY be marked not applicable by a frontmatter mark that carries a required reason. Such a document counts as resolved, while a mark without a reason does not. The not-applicable state is shown separately from present and missing, and a not-applicable document is replaced by a full document when the owner later requests it.
- `[BR-CONST-07]` Constitution blueprints MUST direct the agent to guide the owner instead of inventing. Each undecided point is presented with options, trade-offs and a recommendation, and values only the owner can know are asked for, never asserted. Deferred points are left out of the body and listed under Open Decisions with their reason. Questions come in themed waves of at most four. On an existing codebase, the artifact's scan checklist runs first and its findings are presented for confirmation.
- `[BR-CONST-08]` The UI/UX document MUST be compatible with the public DESIGN.md format: named design tokens, the canonical section order, and sections omitted per product surface with their reason. It is extended with interaction patterns, anti-generic rules and one owner-chosen signature decision. Interaction patterns record patterns, never screen names, menu items, routes or utility class names, and visual values appear only as tokens. Old-format documents stay valid and are migrated only on owner-approved update.
- `[BR-CONST-09]` Constitution and module blueprints MUST keep a line only when it is a project decision with a plausible rejected alternative, is not discoverable from code or configuration, is not a generic practice a capable agent already follows, and stays true for future features. Each blueprint shows one counter-example pair of an instance turned into a rule, scan evidence stays in the conversation, and a section without a project decision is omitted. Why: inventory and boilerplate go stale and hide the few decisions agents need.
- `[BR-CONST-10]` Generic agent-behavior and process blocks (engineering coding constraints and definition of done, security agent constraints, governance versioning and amendment process) MUST be offered once per document and excluded by default. Why: they are identical across projects and do not record a project decision.
- `[BR-CONST-11]` The decision filter MUST also keep each rule in one owning constitution document, with other documents referencing it instead of restating it, and MUST keep only the invariant of a part not built yet, leaving its detail to that part's feature specification. Engineering coding standards state that the quality gates are binding without copying tool configuration, and the UI/UX agent guide references tokens and rules by name without repeating values. Why: tool settings, duplicated rules and premature detail were the largest sources of bloat in real constitutions.
- `[BR-CONST-12]` The constitution flow MUST offer a lean review mode over the core documents and every module that presents per-document Keep, Shrink and Remove proposals with a filter reason, applies only owner-confirmed items in waves of at most four documents under the project's own amendment rules, keeps blocks referenced by an active specification's delta, asks the owner about documents with uncommitted local changes, and reports kept, shrunk and removed items with line counts before and after. Why: existing constitutions otherwise shrink only when an archive happens to touch them.

## 3. Canonical Requirements & Use Cases
### [US-CONST-01] Module Manifest Discovery & Lazy Loading
- **Scenario:** Agent works on a feature within a specific domain
  - **GIVEN** a module specification exists at `.specforce/docs/modules/<domain>.md`
  - **WHEN** the agent identifies affinity via working directory, feature slug, or user prompt
  - **THEN** the agent loads and adheres to the module living spec without loading unneeded domain manifests.

### [US-CONST-02] As-Built Archival Consolidation
- **Scenario:** Feature lifecycle closure and reconciliation
  - **GIVEN** a completed feature specification
  - **WHEN** `/spf.archive` is triggered
  - **THEN** the agent compares original requirements with the actual implemented code/tests and non-destructively merges the updated rules and use cases into the corresponding domain module.

### [US-CONST-03] Addressable Module Blocks
- **Scenario:** Referencing a rule from a specification
  - **GIVEN** a module that declares the prefix `SPEC`
  - **WHEN** a delta modifies `BR-SPEC-03`
  - **THEN** the reference identifies exactly one block in exactly one module.
- **Scenario:** Inconsistent identifiers
  - **GIVEN** a module containing an identifier whose prefix differs from the declared one, or two modules declaring the same prefix
  - **WHEN** a delta targets the module
  - **THEN** the inconsistency is reported as a problem and the delta is invalid.

### [US-CONST-04] Not-Applicable Constitution Document
- **Scenario:** Backend-only project
  - **GIVEN** a project with no user interface
  - **WHEN** the owner confirms the agent's proposal to mark UI/UX not applicable
  - **THEN** the document holds only the mark and its reason, and status counts it as resolved and shows it as not applicable.
- **Scenario:** Feature touches a not-applicable domain
  - **GIVEN** UI/UX marked not applicable
  - **WHEN** planning or implementation touches a user interface
  - **THEN** the agent stops and recommends creating the UI/UX document first.

## 4. Public Integration Surfaces & Contracts
- **Public CLI Commands:**
  - `specforce constitution status [--json]`: Scans and outputs the initialization status of core artifacts (6 standard constitution docs) and discovered module living specs; each artifact reports present, not applicable (with its reason, counted as resolved) or missing.
  - `specforce constitution artifact <slug> [--json]`: Returns blueprint metadata, instructions, and markdown templates for specific core constitution documents or module living specs.
  - `specforce archive instructions`: Emits the sovereign archival protocol and living spec reconciliation directives.
- **Cross-Module Contracts & Dependencies:**
  - Provides canonical living spec templates and reconciliation rules for `agent-kit` archival workflows.
  - Supplies architectural constraints and domain business rules to active spec planning in `spec-management`.

## 5. Operational & Quality Invariants
- Core Constitution artifacts count is fixed to 6 standard documents (`principles.md`, `architecture.md`, `ui-ux.md`, `security.md`, `engineering.md`, `governance.md`).
- Template rendering must be deterministic with zero leftover template placeholders; sections that do not apply are omitted, and deferred points are listed under Open Decisions instead of being invented.
- Module living specs must adhere strictly to the 5 canonical sections without internal code dumps.
- The module template declares the mandatory `prefix` frontmatter and prefixed block identifiers; prefixes are unique across modules.

