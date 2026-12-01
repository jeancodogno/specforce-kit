---
slug: 20261126-2118-constitution-guided-authoring
lens: Balanced full-stack
---

# Technical Design: Constitution Guided Authoring

## 1. Architecture Blueprint

```mermaid
graph TB
    Owner((Project owner)) --> Skill[spf.constitution skill]
    Skill -->|status --json| Status[constitution.GetStatus]
    Skill -->|artifact slug --json| Registry[constitution.Registry]
    Registry --> YAMLs[artifacts/constitution/*.yaml<br/>instruction + scan checklist + template]
    Skill -->|1. scan codebase| Code[(Project codebase)]
    Skill -->|2. waves of <=4 questions| Owner
    Skill -->|3. write| Docs[(.specforce/docs/*.md)]
    Status -->|read frontmatter| Docs
    Status --> TUI[tui.RenderConstitutionStatus]
    SpecSkill[spf.spec / spf.implement] -->|N/A guard| Docs
```

## 2. Document Contracts

### 2.1 Not-applicable stub (any core document)
A core document is not applicable when its file starts with YAML frontmatter that has `status: not_applicable`. The body is one line that repeats the reason.

```markdown
---
status: not_applicable
reason: Backend-only HTTP API; the project has no user interface.
---

# UI/UX

Not applicable: Backend-only HTTP API; the project has no user interface.
```

- `reason` is required. A stub with an empty or missing `reason` is reported as `exists: true`, `not_applicable: false`, so status never counts an unexplained skip as resolved.
- Any other frontmatter, or none at all, means a normal document. This keeps old-format documents valid (US-9.a).
- A leading UTF-8 BOM and CRLF line endings are tolerated. Frontmatter lines have no length limit, and a read error is treated as a normal document, never as a silent pass.

### 2.2 Open decisions (any core document)
A point the owner defers is left out of the body and listed in a final section. The section is omitted when the list is empty:

```markdown
## Open Decisions
- **Secondary brand color:** owner wants to test with users first.
```

In `ui-ux.md`, a whole DESIGN.md section that does not fit the surface or is deferred also goes into the native `omitted` frontmatter list as `{section, reason}`.
Why: the DESIGN.md format already defines `omitted` for exactly this, so its tooling stays happy.

### 2.3 UI/UX document shape (DESIGN.md-compatible, alpha)
- **Frontmatter:** `version: alpha`, `name`, `description`, `surface` (one of `web | mobile | desktop | terminal | cli`; a Specforce extra key), `omitted`, and token maps `colors`, `typography`, `rounded`, `spacing`, `motion`, `components`. Use the format's types: hex colors, `px/rem/em` dimensions, `ms` durations, and `{colors.primary}` references inside `components`. Token names are kebab-case.
- **Canonical sections, in order:** `## Overview`, `## Colors`, `## Typography`, `## Layout`, `## Elevation & Depth`, `## Shapes`, `## Motion`, `## Voice & Content Strategy`, `## Components`, `## Do's and Don'ts`.
- **Specforce extra sections, after the canonical ones:** `## Interaction Patterns` (overlays, feedback, loading, forms, tables, empty states, navigation), `## Anti-Generic Rules`, `## Agent Prompt Guide`, and `## Open Decisions` (only when non-empty).
- **Surface omission matrix** (the instruction tells the agent to omit these with a reason; it is not code):
  - `cli`: Elevation & Depth, Shapes, Motion, and the `rounded` and `motion` tokens.
  - `terminal`: Elevation & Depth and Shapes.
  - `mobile` / `desktop` / `web`: nothing by default.

## 3. CLI Contract

### `specforce constitution status --json`
`ArtifactStatus` gains two fields:

```json
{ "name": "ui-ux", "description": "...", "path": ".specforce/docs/ui-ux.md",
  "exists": true, "not_applicable": true, "reason": "Backend-only HTTP API; ..." }
```

- `reason` uses `omitempty`, so it appears only when `not_applicable` is true.
- `Found` counts every artifact whose file exists, not-applicable stubs included. `Progress` = `Found*100/Total` (formula unchanged). This is US-8.a.
- `ConstitutionStatus` gains `"not_applicable": <int>` (the count).

### TTY render
`RenderConstitutionStatus` has three glyph states, with the name column unchanged:
```
 ● principles       Core values, ...
 ○ ui-ux            n/a: Backend-only HTTP API; the project has no user interface.
 ○ security         AuthZ, roles, ...          (missing, red)
```
- Present: green `BulletGlyph`, then the description.
- Not applicable: `textGrey` `NotApplicableGlyph` (`–`, a new constant in `tui/components.go`), then `n/a: <reason>` in place of the description.
- Missing: red `EmptyBulletGlyph`, then the description.

## 4. Agent Instruction Contracts

### 4.1 `spf.constitution` skill flow (replaces steps 2.C/2.D and the guardrails)
1. **Applicability:** For each targeted artifact, decide from the project's nature whether it fits. If it does not, propose not-applicable with a reason. Write the §2.1 stub only after the owner confirms. In update mode, a stub is replaced by a full document (US-2.c).
2. **Scan (existing codebase only):** Run the artifact's `## Scan Checklist` from its instruction. Present each finding with one example `path:line`. When variants are mixed, report the share of each and ask which one becomes the rule (US-3).
3. **Interview:** Waves of at most 4 questions, grouped by theme. Each question has 2-3 options with trade-offs, and the recommendation comes first with a reason tied to this project. Approving a wave confirms that wave only. Values only the owner can know are asked for and never suggested as fact. A deferred point goes to Open Decisions (§2.2).
4. **Write:** Follow the template. Sections that do not apply are omitted (no placeholders, no empty headings). Prose follows the anti-generic writing rule (§4.3).
5. **Legacy update:** When the existing file does not match the current template, offer a migration that keeps every decision. Move only what the owner approves (US-9.b).
- **Removed rules:** "Consolidate your questions into a single interaction" and "Replace all bracketed placeholders. Do NOT leave any empty templates."

### 4.2 Constitution artifact YAMLs (all 6)
Each `instruction` is rewritten to:
- Drop the "Do not output any placeholder text; replace all sections with concrete project decisions" opener. Replace it with the guide-don't-invent rule: suggest with options, never assert unknown facts, and defer into Open Decisions.
- Add a `## Scan Checklist` block:
  - **principles:** README/product docs, existing user roles, feature flags.
  - **architecture:** directory layering, dependency direction (imports), persistence and external clients, entry points.
  - **ui-ux:** the US-3.b list plus icon library, theme or token files, and fonts in use.
  - **security:** auth mechanism, role and permission checks, secret loading, logging of sensitive data, input validation.
  - **engineering:** language and lint config, test layout and runner, naming, error-handling pattern, CI files.
  - **governance:** CONTRIBUTING, CI and release workflows, branch protection hints, CODEOWNERS.
- Remove stack-specific examples that the agent tends to copy (Vue 3, PHP, Tailwind-as-default, "API Gateway" macro-flow) and AI-toned theme examples ("Industrial Mission Control", "Editorial Luxury"). Generic wording replaces them.
- `ui-ux.yaml`: the template becomes §2.3. The instruction asks the surface first and applies the omission matrix. It adds a WCAG AA warn-and-suggest contrast check that never overrides the owner's value (US-5.d). `## Anti-Generic Rules` must list banned patterns: purple/blue gradients by default, uniform large radius with soft shadow on everything, emoji used as icons, identical card grids, generic hero copy, filler words such as "seamless", "unlock", "elevate". It also requires at least one owner-chosen signature decision (US-6.a).

### 4.3 Anti-generic writing rule (all 6 YAMLs and the skill)
One shared paragraph: write short, concrete, project-specific sentences; no marketing adjectives, filler or hype verbs; no rule without a concrete subject; no example text copied from the template.

### 4.4 N/A guard in `spf.spec` and `spf.implement`
One rule added to each skill's grounding step: when constitution status shows `not_applicable: true` for a document whose domain the feature touches, HALT. Tell the owner the document is marked not applicable (quoting the reason) and recommend running `spf.constitution` to create it before continuing (US-7.a).

## 5. File & Component Inventory

**Backend:**
- `src/internal/constitution/status.go` -> `ArtifactStatus` (+`NotApplicable`, `Reason`), `ConstitutionStatus` (+`NotApplicable` count), `GetStatus` reads the frontmatter of each existing file through a new unexported `readApplicability(path) (bool, string)`.
  Why: keep the frontmatter parser inside the `constitution` package; importing `spec.splitFrontmatter` would add a cross-domain dependency.
- `src/internal/constitution/status_test.go` -> cases for stub, stub without reason, normal file, old-format file, and missing file.
- `src/internal/tui/constitution.go` -> `RenderConstitutionStatus` adds the three-state glyph and the `n/a: <reason>` text.
- `src/internal/tui/constitution_test.go` -> render case for not applicable.

**Agent kit:**
- `src/internal/agent/artifacts/constitution/{principles,architecture,ui-ux,security,engineering,governance}.yaml` -> instruction and template rewrite per §4.2/§4.3. `ui-ux.yaml` takes the §2.3 template.
- `src/internal/agent/kit/skills/spf-constitution/SKILL.yaml` -> flow per §4.1.
- `src/internal/agent/kit/skills/spf-spec/SKILL.yaml`, `src/internal/agent/kit/skills/spf-implement/SKILL.yaml` -> N/A guard per §4.4.

**Docs:**
- `docs/en/artifacts.md`, `docs/pt/artifacts.md`, `docs/es/artifacts.md` -> describe not-applicable documents, the scan, and the DESIGN.md-compatible UI/UX.
