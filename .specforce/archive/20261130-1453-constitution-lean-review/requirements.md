---
slug: 20261130-1453-constitution-lean-review
lens: Balanced full-stack
---

# Feature: Constitution Lean Review

## 0. Review Brief
- **Changes:**
  - The decision filter gains two rules: each rule has one owning document, and parts not built yet keep only their invariant.
  - Engineering coding standards stop copying tool configuration, and the UI/UX agent guide points to tokens instead of repeating values.
  - The constitution flow gains a lean review mode that shrinks an existing constitution and its modules with owner-confirmed Keep, Shrink and Remove proposals.
- **Decisions:**
  - Lean review is a mode of the existing constitution flow, with no new command; proposals live in the conversation, never in a report file.
  - Blocks referenced by an active specification's delta are always kept and reported.
  - The project's own amendment rules (approval, version bump, date) are followed when present.
- **Review closely:** US-3.c, US-3.e, US-4.b.

## 1. Context
The previous change stops new constitutions from growing, but existing constitutions stay bloated with tool-enforced rules, duplicated rules and specifications of parts not built yet until an archive happens to touch each document. A lean review lets an owner shrink them in one guided pass.

## 2. Out of Scope (Anti-Goals)
- A new command or a written review report file.
- Automatic changes without owner confirmation.
- Shrinking archived specifications or anything outside the constitution and modules.

## 3. Requirements

### [US-1] Two More Filter Rules
AS A project owner, I WANT the decision filter to forbid duplication and premature detail, SO THAT each rule is written once and documents do not specify what does not exist.
- **a.** A rule already owned by another constitution document → the current document references it instead of restating it.
- **b.** A rule concerns a part of the product that is not built yet → only its invariant is kept, and the detail (event names, metric lists, log fields, formats) is left to that part's feature specification.

### [US-2] Gates Instead of Copied Configuration
AS A project owner, I WANT coding standards and the agent guide to point to their sources, SO THAT the constitution does not go stale when tooling or tokens change.
- **a.** Generating engineering → coding standards state in one line that the project's quality gates are binding and that suppressions need approval, without copying formatter, linter, type-check or complexity settings.
- **b.** Generating UI/UX → the agent guide references tokens and rules by name and never repeats color values, palettes or component class lists; example prompts are not added.

### [US-3] Lean Review Mode
AS A project owner, I WANT to ask the constitution flow to review an existing constitution, SO THAT it shrinks to the decisions that matter in one guided pass.
- **a.** The owner asks to review, shrink or clean up the constitution → the flow enters lean review over the core documents and every module.
- **b.** Each reviewed document → the owner sees a proposal listing items as Keep, Shrink or Remove, each with a one-line reason drawn from the filter, before anything is written.
- **c.** A module block is referenced by an active specification's delta → it is marked Keep with that reason and never changed.
- **d.** A legacy module is reviewed → the proposal moves it to the lean module shape, keeping use cases only as invariants when they carry a rule.
- **e.** A document has uncommitted local changes → the owner is told and chooses to review on top, skip it, or stop.
- **f.** The owner rejects an item → it stays unchanged.
- **g.** Every proposed item is Keep → the document is reported as already lean and not written.

### [US-4] Confirmed and Governed Application
AS A project owner, I WANT lean review changes applied only with my confirmation and under my project's amendment rules, SO THAT the review never bypasses governance.
- **a.** Proposals are presented in waves of at most four documents → only confirmed items are applied.
- **b.** The project's governance document defines amendment rules (approval, version bump, date) → each changed document follows them.
- **c.** The review ends → the summary lists per document the items kept, shrunk and removed, and the line count before and after.

## 4. General Rules
- **Domain:** No owner value is removed or changed without explicit owner confirmation. A lean review never edits specifications or archived material.
- **Interface:** Lean review runs inside the existing constitution flow; no new command is added.
