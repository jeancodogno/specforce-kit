---
slug: 20261130-1409-lean-constitution-and-modules
lens: Balanced full-stack
---

# Technical Design: Lean Constitution and Modules

## 1. Architecture Blueprint

```mermaid
graph TB
    Filter["Decision filter (4 questions + counter-example)"] --> CYAML["artifacts/constitution/*.yaml"]
    Filter --> MYAML["artifacts/constitution/module.yaml"]
    Filter --> Archive["kit/instructions/archive.md"]
    CSkill["spf-constitution SKILL"] -->|opt-in question once per doc| CYAML
    SpecSkill["spf-spec SKILL"] -->|delta: BR only| Delta["spec/delta.go ParseDelta"]
    Delta -->|ADDED US block = problem| Check["specforce spec delta check"]
    Archive -->|None required default, prune with confirmation, budget| Docs[".specforce/docs/**"]
```

The decision filter is prose, not code: the same four questions and one counter-example pair are written into each blueprint `instruction` and into the archive instructions. The only Go behavior change is the delta parser rejecting new use-case blocks.

## 3. API & Interfaces (The Contract)
- **`specforce spec delta check <slug>`:** an `## ADDED` block written as a `###` heading with a `[NEW:<key>]` token (kind `US`) is reported as the problem `ADDED [NEW:<key>]: new use-case blocks are not accepted; record behavior as a rule block` and the delta status is `invalid`. `## MODIFIED` and `## REMOVED` items of kind `US` keep today's behavior.
  Why: legacy modules must keep working while no new use-case block is created.
- **Module template sections (contract read by the archive and agents):** frontmatter `prefix`, then `## 1. Scope`, `## 2. Invariants` (bullets `[BR-<PREFIX>-NN]`, each with a `Why:` clause), `## 3. Contracts`, `## 4. Decisions`, `## 5. Pitfalls` (optional). Rule block syntax is unchanged, so `LoadModule` and fingerprints keep working.
- **Archive summary format:** `**Constitution Updates:**` and `**Module Living Specs Consolidated:**` lines become per-document `Added / Changed / Removed` lists, or `None required`.

## 4. File & Component Inventory

**Backend:**
- `src/internal/spec/delta.go` -> `ParseDelta`: append the problem above when `op == DeltaOpAdded`, the token has the provisional prefix and `rb.Kind == BlockKindUseCase`.
- `src/internal/spec/delta_test.go` -> cases: ADDED use case rejected; ADDED rule accepted; MODIFIED and REMOVED legacy use case accepted.

**Constitution blueprints:**
- `src/internal/agent/artifacts/constitution/principles.yaml` -> add the decision filter and a counter-example pair; Golden Rules are project decisions only.
- `src/internal/agent/artifacts/constitution/architecture.yaml` -> `## Directory Structure` and `## Directory & Naming Standards` become `## Boundaries & Dependency Rules`; `## Stack & Tooling Baseline` lists only choices with their rejected alternative; decision filter, counter-example, scan evidence stays in the conversation.
- `src/internal/agent/artifacts/constitution/engineering.yaml` -> the `AI Coding Constraints & Test Invariance` block and the generic DoD checklist move into the instruction as an opt-in block offered once (default exclude); template keeps only project slots; decision filter and counter-example.
- `src/internal/agent/artifacts/constitution/security.yaml` -> `AI Security Constraints` becomes the opt-in block; decision filter and counter-example.
- `src/internal/agent/artifacts/constitution/governance.yaml` -> SemVer policy and amendment process become the opt-in block; decision filter and counter-example.
- `src/internal/agent/artifacts/constitution/ui-ux.yaml` -> abstraction rule (no screen names, menu items, routes or utility classes; visual values only as tokens), scan evidence stays in the conversation, navigation counter-example (sidebar item list → navigation placement rule per surface), decision filter. Canonical section headings are unchanged.
  Why: the DESIGN.md section order is a tested contract.
- `src/internal/agent/artifacts/constitution/module.yaml` -> new description, instruction and template with the five lean sections; legacy `[US-*]` blocks are described as tolerated and migrated by the archive.

**Kit:**
- `src/internal/agent/kit/skills/spf-constitution/SKILL.yaml` -> ask once per document for the opt-in generic block, default exclude; omit sections without a decision.
- `src/internal/agent/kit/skills/spf-spec/SKILL.yaml` -> step f: deltas carry rule blocks only; legacy use cases may be modified or removed, never added.
- `src/internal/agent/kit/instructions/archive.md` -> steps 4 and 5 rewritten: decision filter, "None required" default, bug-to-rule only when it can recur and no test or lint prevents it, prune proposals with owner confirmation, lazy legacy module migration, budgets (~60 lines core doc, ~80 lines module), Added/Changed/Removed summary; Living Spec purity guardrail updated to drop BDD wording.
- `src/internal/agent/kit_behavior_test.go` -> assertions for: archive "None required" default, prune requires confirmation, budgets, no BDD accumulation; constitution skill opt-in question.
- `src/internal/constitution/registry_test.go` -> assertions for the decision filter marker in every blueprint, ui-ux abstraction rule, module lean sections, and absence of `AI Coding Constraints` in the engineering template.

**Docs:**
- `docs/en/artifacts.md`, `docs/es/artifacts.md`, `docs/pt/artifacts.md` -> describe the decision filter, opt-in generic blocks, lean module sections and pruning archive.
