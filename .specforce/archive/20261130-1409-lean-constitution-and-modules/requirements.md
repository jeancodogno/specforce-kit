---
slug: 20261130-1409-lean-constitution-and-modules
lens: Balanced full-stack
---

# Feature: Lean Constitution and Modules

## 0. Review Brief
- **Changes:**
  - The constitution and module documents only record project-specific decisions, filtered by one shared four-question test.
  - Modules move to five lean sections (Scope, Invariants, Contracts, Decisions, Pitfalls) without accumulated use-case scenarios.
  - Archive defaults to "no change", may condense or remove obsolete content with owner confirmation, and reports added, changed and removed items.
- **Decisions:**
  - Generic agent-behavior blocks stay available but are excluded unless the owner opts in once per document.
  - Legacy use-case blocks are tolerated in existing modules and migrated lazily when the archive touches that module; new use-case additions are rejected.
  - Size budgets are advisory, never blocking.
- **Review closely:** US-1, US-4.c, US-5.b, US-6.

## 1. Context
Generated constitutions and modules accumulate inventory, generic best practices and per-feature scenarios that capable agents do not need, which hides the few project-specific decisions that matter. Keeping only decisions makes the documents cheaper to read and keeps them true as the project grows.

## 2. Out of Scope (Anti-Goals)
- A bulk migration command or a one-shot rewrite of existing modules or constitutions.
- A hard size limit enforced by any command.
- Removing support for existing use-case blocks in module documents.
- Rewriting this repository's own constitution and module documents as part of this feature.

## 3. Requirements

### [US-1] Shared Decision Filter
AS A project owner, I WANT every constitution and module line to pass one decision test, SO THAT the documents hold only what an agent cannot learn elsewhere.
- **a.** A candidate line is kept only when it is a decision with a plausible rejected alternative, is not discoverable from the code or configuration, is not a generic practice a capable agent already follows, and stays true for future features → it is written.
- **b.** A candidate line fails any of the four questions → it is left out, without asking the owner.
- **c.** Each constitution and module blueprint shows one "not this / this instead" counter-example pair of an instance turned into a rule → the agent sees the expected level of abstraction.

### [US-2] Rules Instead of Inventory
AS A project owner, I WANT inventory-shaped sections turned into rule-shaped sections, SO THAT documents do not go stale when a screen, folder or dependency is added.
- **a.** Generating architecture → the directory section records dependency and boundary rules, not a folder tree, and the stack section lists only choices with their rejected alternative.
- **b.** Generating UI/UX → interaction patterns record patterns (e.g., where primary navigation lives on each surface), never screen names, menu items, routes or utility class names; visual values appear only as tokens.
- **c.** Code scan evidence (file and line locations) → used in the conversation with the owner, never copied into the document.
- **d.** A section has no project decision → it is omitted instead of filled.

### [US-3] Opt-in Generic Blocks
AS A project owner, I WANT generic agent-behavior and process blocks offered once instead of written by default, SO THAT my constitution is not padded with boilerplate.
- **a.** Generating engineering, security or governance → the owner is asked once per document whether to include its generic block, with "do not include" as the default.
- **b.** Owner accepts → the generic block is written as offered.
- **c.** Owner declines or does not answer → the document has no generic block and no placeholder for it.

### [US-4] Lean Module Shape
AS A project owner, I WANT modules to describe only what must be known before touching a domain, SO THAT they stop growing with every archived feature.
- **a.** A new module is generated → it has Scope (including what the domain is not), Invariants as rule blocks each with its reason, Contracts limited to stable public surfaces, Decisions with the rejected alternative, and an optional Pitfalls section.
- **b.** A module would need use-case scenarios, feature history or service levels without a real measured requirement → they are left out; behavior is proven by tests and history stays in the archive.
- **c.** A planning delta tries to add a new use-case block → the delta check reports it as a problem.
- **d.** A planning delta modifies or removes an existing legacy use-case block → it is accepted.

### [US-5] Pruning Archive
AS A project owner, I WANT the archive to prefer no change and to propose pruning, SO THAT documents stay lean over time.
- **a.** The archived feature introduces no new project decision and reveals no repeatable failure → the archive reports "None required" for the constitution and modules.
- **b.** A bug is found during the feature → it becomes a rule only when it can recur and no test or lint can prevent it.
- **c.** The archive finds obsolete, duplicated or generic content in a touched document → it proposes condensing or removing it, and applies it only after the owner confirms.
- **d.** The archive touches a legacy module → it proposes moving it to the lean shape, turning use cases into invariants only when they carry a rule.
- **e.** The archive finishes → the summary lists added, changed and removed items per document.

### [US-6] Advisory Size Budget
AS A project owner, I WANT a size target per document, SO THAT the agent notices when a document is growing.
- **a.** A core constitution document exceeds about 60 lines or a module exceeds about 80 lines → the archive proposes condensing it.
- **b.** A document exceeds its budget → no command fails or blocks.

## 4. General Rules
- **Domain:** No owner value is removed or condensed without the owner's confirmation. Existing documents stay valid; nothing breaks for projects that have legacy module blocks.
- **Interface:** All guidance is delivered through the existing generation, planning and archive flows; no new command is added.
