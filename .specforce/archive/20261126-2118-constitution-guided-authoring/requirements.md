---
slug: 20261126-2118-constitution-guided-authoring
lens: Balanced full-stack
---

# Feature: Constitution Guided Authoring

## 0. Review Brief
- **Changes:**
  - The constitution flow guides the project owner to decide: each open point comes with options, trade-offs and a recommendation, and nothing is invented.
  - Any constitution document can be marked "not applicable" with a reason. On an existing codebase, the flow first scans its real patterns and asks the owner to confirm them.
  - The UI/UX document follows the public DESIGN.md format, adapts to the product surface, and gains anti-generic rules.
- **Decisions:** Not applicable is recorded inside the document itself. An undecided point is left out with its reason. Old-format documents stay valid and are migrated only on update.
- **Review closely:** US-2, US-3.c, US-5, US-7.

## 1. Context
The constitution flow orders the agent to fill every section with concrete decisions. This pushes it to invent colors, fonts, stacks and rules the owner never chose. The flow must instead guide the owner to the best decision, ground itself in the real codebase, and stay credible: nothing invented, nothing that reads as AI-generated.

## 2. Out of Scope (Anti-Goals)
- Recording where each decision came from (user, codebase, derived). This was rejected.
- Running or bundling the external DESIGN.md linter tool.
- Renaming the UI/UX document or changing where constitution documents live.
- Forcing old-format documents to migrate, or flagging them as outdated.
- Changing the spec, implement or archive flows beyond the not-applicable guard in US-7.

## 3. Requirements

### [US-1] Guided decisions instead of invented ones
AS A project owner, I WANT every undecided point presented with options, trade-offs and a recommendation, SO THAT I make the call and the agent never fills gaps on its own.
- **a.** A point the owner has not decided → the agent shows 2-3 options, the trade-off of each and a recommendation justified by this project, and writes only what the owner picks.
- **b.** A factual value only the owner can know (brand color, product name, persona, compliance regime, service level) → the agent asks for it and never proposes a made-up value as fact.
- **c.** The owner says they cannot decide yet → the point is left out of the document and recorded as pending with its reason.
- **d.** The owner gives a vague answer → the agent asks again before writing.

### [US-2] Not applicable documents
AS A project owner, I WANT to mark any constitution document as not applicable with a reason, SO THAT a backend-only project is not asked to define visual rules.
- **a.** The agent judges from the project's nature that a document does not fit → it proposes "not applicable" with its reason, and records it only after the owner confirms.
- **b.** A document is marked not applicable → the document holds only that mark and its reason, and the project counts it as resolved.
- **c.** The owner later wants a not-applicable document → the update flow replaces the mark with a full document.

### [US-3] Codebase pattern scan
AS A project owner with an existing codebase, I WANT the agent to scan the code for the patterns each document covers before asking me, SO THAT the constitution describes what the project really does.
- **a.** A codebase exists → before interviewing, the agent works through that document's scan checklist and presents the patterns found, each with an example location, for the owner to confirm, promote to rule or correct.
- **b.** For UI/UX, the checklist covers at least: button icons and variants, drawer versus modal and the content of overlay headers, colors actually used, feedback style (toast, inline, banner), loading style, form label placement and validation timing, table actions and pagination, and empty states.
- **c.** A pattern is used inconsistently → the agent reports the share of each variant and asks which one becomes the rule.
- **d.** No codebase exists → the scan is skipped and the interview starts directly.

### [US-4] Interview in themed waves
AS A project owner, I WANT the interview delivered in small themed waves, SO THAT each decision gets attention instead of being lost in one long form.
- **a.** A document needs input → questions come in waves of at most 4, grouped by theme, each with its recommendation first.
- **b.** The owner approves all recommendations of a wave → only that wave is confirmed; later waves are still asked.

### [US-5] UI/UX in the DESIGN.md format
AS A project owner, I WANT the UI/UX document to follow the public DESIGN.md format, SO THAT agents and design tools read one standard source of visual truth.
- **a.** The UI/UX document is written → its exact values are stored as named design tokens, and its sections follow the DESIGN.md canonical order (overview, colors, typography, layout, elevation, shapes, motion, voice, components, do's and don'ts).
- **b.** Specforce needs rules the format lacks → they are added as extra sections, covering at least interaction patterns and anti-generic rules.
- **c.** The agent asks first which surface the product has (web, mobile, desktop, terminal, command line) → sections that do not fit that surface are left out with their reason.
- **d.** Colors are chosen by the owner → the agent checks text-on-surface contrast and warns when it falls below WCAG AA. It may suggest an adjusted value but never replaces the owner's value on its own.

### [US-6] Anti-generic output
AS A project owner, I WANT the constitution and the UI it governs to avoid generic AI patterns, SO THAT the product does not look or read as machine-made.
- **a.** The UI/UX document is written → it includes a list of banned generic visual patterns and at least one signature visual decision chosen by the owner.
- **b.** Any constitution document is written → its prose avoids AI marketing jargon and filler, and the guidance no longer carries example phrases that pull toward that tone.

### [US-7] Planning guard for not-applicable documents
AS A project owner, I WANT planning and implementation to stop when a feature touches a not-applicable document's domain, SO THAT the agent does not invent rules where none were set.
- **a.** A feature touches the domain of a document marked not applicable (for example, a first screen in a backend project) → the agent stops, explains the mark, and recommends running the constitution flow to create that document before continuing.

### [US-8] Status shows not applicable
AS A project owner, I WANT the constitution status to distinguish not-applicable documents, SO THAT I can see at a glance what was skipped on purpose.
- **a.** A document is marked not applicable → status lists it as not applicable, distinct from present and missing, and counts it toward completion.
- **b.** The document file is missing → status still shows it as missing.

### [US-9] Existing constitutions stay valid
AS A project owner with a constitution in the old format, I WANT it to keep working, SO THAT upgrading Specforce breaks nothing.
- **a.** An old-format document exists → status and all flows treat it as present and valid.
- **b.** The owner runs the update flow on an old-format document → the agent offers to migrate it to the new format, keeps every existing decision, and moves only what the owner approves.

## 4. General Rules
- **Domain:** The agent may suggest, but it never writes a decision, value or rule the owner did not confirm or the codebase does not show. Constitution documents keep their current names and locations.
- **Interface:** The status view shows three distinct states: present, not applicable and missing.
