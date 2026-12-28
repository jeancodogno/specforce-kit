---
slug: 20261130-1731-lean-spec-templates
lens: Balanced full-stack
---

# Feature: Lean Spec Templates

## 0. Review Brief
- **Changes:**
  - Spec templates give each piece of information one owner and drop generic, decorative or duplicated sections.
  - The bug templates shrink: no code in the fix blueprint, evidence folded into the root cause, no repeated description.
  - A failed task stays visibly failed in checklist roadmaps through a dedicated checkbox mark.
- **Decisions:**
  - Removed template sections stay readable in existing roadmaps; parser support is only dropped in a future major version.
  - The rule that an acceptance check exercises a cited scenario is guidance only, never validated.
- **Review closely:** US-4.a, US-4.c, US-5.b.

## 1. Context
Spec templates still ask for sections that repeat other sections, restate the constitution or invite generic text, which makes specs longer to write and review without adding information. A failed task in a checklist roadmap is also silently shown as pending, so a resumed implementation never sees the failure.

## 2. Out of Scope (Anti-Goals)
- Removing parser support for the State line or the Pre-emptive Mitigations section.
- Any new validation or warning about acceptance checks.
- Rewriting existing or archived specifications.
- Changes to the feature requirements template.

## 3. Requirements

### [US-1] One Owner per Piece of Information
AS A project owner, I WANT each fact of a spec written in one place, SO THAT reviewers read it once and copies never drift apart.
- **a.** A design records a rule in its contract → the file inventory points to the contract instead of restating the rule.
- **b.** A design touches authorization → it references the project's security rules and states only what changes.
- **c.** A task needs a recorded decision as a constraint → it cites the decision instead of repeating it.

### [US-2] Contract and Diagram Fit the Change
AS A project owner, I WANT the design contract and diagram to match the real change, SO THAT designs for command-line tools, libraries or screens are not padded with web-service fields.
- **a.** The change exposes a command, library function, screen or web endpoint → the contract is written in that surface's own terms.
- **b.** The change involves a flow across three or more components, related data entities or a state machine → a diagram is drawn.
- **c.** The change has none of those → no diagram is drawn and no justification is written.
- **d.** A persistence change is described → only what cannot be deduced from the code is recorded.

### [US-3] Lean Roadmap
AS A project owner, I WANT the roadmap to hold only tasks and their proofs, SO THAT risks and progress are not recorded twice.
- **a.** A new roadmap is generated → it has no Pre-emptive Mitigations section; risks live in the task constraints.
- **b.** A new roadmap is generated → tasks carry no State line; the checkbox records progress.
- **c.** A task cites scenarios in its Context → its acceptance check is expected to exercise at least one of them.
- **d.** An existing roadmap has a Pre-emptive Mitigations section or State lines → it keeps working as before.

### [US-4] Lean Bug Specifications
AS A project owner, I WANT bug specs to tell the failure once, SO THAT the root cause stands out and nothing is restated.
- **a.** A bug requirements document is generated → it has the Review Brief (with the impact), Reproduction Steps, Root Cause, regression criteria and optional Constraints, and no separate issue description or evidence section.
- **b.** The root cause is written → it states the cause, the evidence proving it and where it lives as file and symbol, never line numbers; when a discovery proposal exists, it points to the proposal's evidence instead of copying it.
- **c.** Reproduction steps are written → they end at the triggering action; the expected versus actual contrast lives only in the first regression scenario.
- **d.** A bug design is generated → it has no code snippet and no regression strategy section; side effects appear only for a real risk; changed code is named as file and symbol, with an optional one-line reason.

### [US-5] Failed Tasks Stay Visible
AS A project owner, I WANT a failed task to stay failed in a checklist roadmap, SO THAT a resumed implementation asks how to handle it.
- **a.** A checklist task is marked failed → its checkbox shows the failed mark and the implementation status reports it as failed.
- **b.** A roadmap has a failed mark written by hand or by an earlier run → it is read as failed.
- **c.** A failed task is later marked pending, in progress or finished → the checkbox shows that state.

## 4. General Rules
- **Domain:** Every roadmap and specification valid before this change stays valid and keeps its reported task states.
- **Interface:** The failed mark is the only new checkbox mark; the existing pending, in-progress and finished marks keep their meaning.
