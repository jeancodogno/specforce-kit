[ [English](artifacts.md) | [Português](../pt/artifacts.md) | [Español](../es/artifacts.md) ]

# Specforce Artifacts

To orchestrate AI agents without piling up unnecessary context, Specforce splits the project's knowledge into focused documents called **Artifacts**. This page explains each of them and the lifecycle rules that decide what the agent produces and why a step can be blocked. Skills are referred to by name (for example [`spf.spec`](supported-tools.md#invoking-skills)).

## 1. Constitution (`.specforce/docs/`)

The **Constitution** lives in your project's `.specforce/docs/` folder. It holds the durable rules of the system and is created and maintained with `spf.constitution`:

- **`principles.md`**: core values, philosophy and technical axioms.
- **`architecture.md`**: system boundaries, dependency direction and persistence topology.
- **`ui-ux.md`**: visual direction, interaction patterns and aesthetic rules (when applicable).
- **`security.md`**: authorization, roles, permissions and data protection.
- **`engineering.md`**: coding standards, testing strategy and refactoring guidelines.
- **`governance.md`**: lifecycle rules, ownership and AI boundaries.
- **`modules/<module>.md`**: living specs of each domain, updated at archive time from the spec deltas.

The documents are not loaded all at once: the agent reads the ones relevant to the task at hand. The constitution authoring, lean format, pruning archive and lean review behaviors below apply from 1.2.0 onward; earlier constitutions and modules stay valid.

**Guided authoring.** When `spf.constitution` works on an existing codebase, it first scans the code for what is already established (for example dependency direction, test layout, error handling) and shows each finding with an example `path:line`. It then interviews you in short waves of at most 4 questions, with options and a recommendation. Points you defer are kept under `## Open Decisions` in the document.

**Not applicable documents.** If a document does not fit the project (for example `ui-ux.md` in a CLI with no interface), `spf.constitution` proposes marking it as not applicable and records the reason. The file holds only a one-line stub with `status: not_applicable`. `spf.spec` and `spf.implement` stop when a feature touches a domain marked not applicable and recommend creating the document first.

**Lean documents.** Every document keeps only what passes the decision filter: a decision with a plausible rejected alternative, not discoverable from the code, not a generic practice a capable agent already follows, and still true for future features. Sections without a decision are omitted. Generic boilerplate (for example AI coding constraints or a SemVer policy) is an opt-in block: `spf.constitution` asks once per document and leaves it out by default.

**Lean modules.** A module living spec has the sections Scope, Invariants (rule blocks with a `Why:`), Contracts, Decisions and an optional Pitfalls. Legacy modules with use cases keep working and are migrated when the archive touches them.

**Pruning archive.** `spf.archive` defaults to "None required" for the Constitution. It turns a bug into a rule only when it can recur and no test or lint can prevent it, proposes condensing or removing obsolete, duplicated or generic content in the documents it touches, and applies changes only after your confirmation. Size budgets (about 60 lines per core document, 80 per module) are advisory and never block.

**Lean review.** Ask `spf.constitution` to review, shrink or clean up the constitution and it runs a lean review over every core document and module. For each document it first shows a proposal marking items Keep, Shrink or Remove, each with a one-line reason from the decision filter. Two filter rules matter here: a rule already owned by another document is referenced, not restated, and for a part not built yet only its invariant is kept while the detail waits for that part's feature spec. Module rules referenced by an active spec's delta are always kept, legacy modules move to the lean module shape, and documents with uncommitted changes are flagged so you choose to review on top, skip or stop. Proposals come in waves of at most four documents, only confirmed items are applied (following your governance amendment rules, such as a version bump), a document with nothing to change is reported as already lean, and the summary shows line counts before and after. Specifications and archived material are never edited.

`ui-ux.md` follows the [DESIGN.md](https://github.com/google-labs-code/design.md) format: design tokens in the frontmatter and the visual rules in the body, so design tools can read it.

## 2. The specification package (`.specforce/specs/<timestamp>-<slug>/`)

Every change starts with a specification created by `spf.spec`. Its folder can contain:

- **`spec.yaml`**: metadata managed by the CLI: type, size, delta declaration and seal, refinement audit, task time logs and the QA report.
- **`proposal.md`** *(optional)*: the formalized result of a `spf.discovery` session (problem, verified findings, decisions, open questions, suggested type and size). Planning reuses it instead of asking again.
- **`requirements.md`**: the "what" and "why". It opens with a short Review Brief for the reviewer (what changes, the decisions taken, what to review closely). Each user story has lettered one-line acceptance scenarios (`a.` situation → result), and rules that apply to the whole feature are stated once under General Rules. No technical details. This format applies from 1.1.0 onward; specs written earlier stay valid.
- **`design.md`**: the "how": architecture, contracts and the file and component inventory. No final code.
- **`tasks.md`**: the atomic execution roadmap (see [Task format](#5-task-format)).
- **`deltas/<module>.md`**: the proposed changes to each affected module living spec (see [Module deltas](#6-module-deltas)).

Which of these files are required depends on the spec size.

## 3. Sizes

Every spec has a size, chosen at creation (`specforce spec init <slug> --size <size>`) and changeable later with `specforce spec resize`. The default size is `medium`.

| Size | Required artifacts | Module delta |
|---|---|---|
| `small` | `tasks.md` | Exempt |
| `medium` (default) | `requirements.md`, `tasks.md` | Required (or `delta.impact: none`) |
| `large` | `requirements.md`, `design.md`, `tasks.md` | Required (or `delta.impact: none`) |
| `complex` | `requirements.md`, `design.md`, `tasks.md` | Required (or `delta.impact: none`) |

- Implementation stays blocked until every artifact required by the size exists.
- Promoting a spec (for example `small` to `large`) marks the new artifacts as missing; demoting it relaxes validation and keeps existing files as reference.
- In `small` specs, tasks may omit the `**Context:** [US-X]` link; from `medium` up, every task must link to a requirement.
- `large` and `complex` roadmaps must include a Black-box Scenarios section (see below).

## 4. Bug specs

A spec created with `--type bug` uses the bug variants of the planning artifacts, from the templates `bug-requirements` and `bug-design`:

- **Requirements (`bug-requirements`)**: a short Review Brief (the Fix item includes the impact), concrete reproduction steps that end at the triggering action, an evidence-based Root Cause (cause, proof and `file -> symbol` location, never line numbers) and regression acceptance criteria (`[FIX-x]`) written as lettered one-line scenarios, plus optional constraints. When the root cause is not established, the agent stops to ask or recommends `spf.discovery` instead of guessing.
- **Design (`bug-design`)**: the code paths to change as `[File] -> Symbol` with an optional one-line `Why:`, and side effects only when there is a real risk. No code snippets and no regression strategy.
- **Roadmap**: the first task is a regression test that fails before the fix (a `[RED]` task). No fix task may come before it.

The files keep the usual names (`requirements.md`, `design.md`, `tasks.md`).

## 5. Task format

Each task in `tasks.md` is a checklist item whose title starts with an action verb (Create, Modify, Remove, Move or Rename) and states the outcome, such as `- [ ] T1.1: Create the SenderAvatar component with a tooltip`. The title is never bold. Its fields follow as separate paragraphs indented under the task, consecutive tasks of a phase are separated by a `---` line, and phase names state the outcome they deliver. This layout applies from 1.1.0 onward; earlier roadmaps stay valid. The fields are:

- **`**Target:**`**: the exact file path or CLI command the task changes.
- **`**Context:**`**: the requirements it implements and the scenario letters it covers (`[US-1] a, b · [US-2] c`), mandatory from `medium` up.
- **`**Constraints:**`** *(optional)*: only what the implementer cannot deduce from the design and the code (a pitfall, a deviation from convention, a referenced design decision), each saying what goes wrong if it is ignored. Never a repeated requirement, a repeat of another task's constraint, the obvious implementation or a data contract. No signatures, constants or code snippets.
- **`**Acceptance Check:**`**: a single non-interactive command or test scenario with an observable expected result. Criteria needing human judgment are rewritten or flagged as not verifiable.

Rules:
- The checkbox mark carries the progress: `[ ]` pending, `[/]` in progress, `[x]` finished, `[!]` failed (from 1.2.0 onward). There is no separate `**State:**` line.
- Every task changes at least one product file or artifact. Verification-only tasks (run the full suite, a smoke run, a build check) are forbidden: that belongs to the independent QA step and the `on_all_tasks_finished` hooks.
- Black-box checks go in a non-executable `## 3. Black-box Scenarios` section after the task phases, never as tasks. Each scenario (`S1`, `S2`...) links to a requirement and states one command and its expected result. The section is mandatory for `large` and `complex`, optional for `medium` specs that produce a runnable artifact, and omitted for `small`.
- `specforce spec status` shows non-blocking warnings for tasks containing code blocks or citing more than three file paths.

## 6. Module deltas

From `medium` up, a spec must declare how it changes the module living specs in `.specforce/docs/modules/` before implementation:

- **Delta documents**: one `deltas/<module>.md` per affected module, with `## ADDED`, `## MODIFIED` and `## REMOVED` sections carrying complete blocks. From 1.2.0 onward, deltas add rule blocks only (legacy use cases may be modified or removed, never added). New rules use provisional `NEW:<key>` keys; final identifiers are allocated at archive time.
- **No impact**: when no module changes, the spec declares `delta.impact: none` in `spec.yaml` instead.
- **Seal**: `specforce spec delta seal <slug>` records fingerprints of the blocks the delta modifies or removes. If another spec changes the same block afterwards, the delta check reports a conflict and the delta must be redone against the current module and sealed again.
- **States** reported by `specforce spec delta check <slug>`:
  - `none`: `delta.impact: none` is declared.
  - `exempt`: a `small` spec without delta.
  - `missing`: a delta is required but not written.
  - `pending`: the delta is not yet reflected in the modules.
  - `applied`: the modules match the delta.
  - `invalid`: the delta is malformed or conflicts with the current modules.
- **Archive gate**: `spf.archive` applies the delta to the modules; a spec is archived only when its state is `applied`, `none` or `exempt`.

## 7. QA report

After implementation, `spf.implement` runs an independent QA step: a tester who did not implement any task checks every acceptance criterion (and every delta item and black-box scenario) and gives each one a verdict:

- **`PASSED`**: verified with evidence.
- **`FAILED`**: the criterion is not met. Failed criteria trigger at most two correction cycles before the agent escalates to you.
- **`NOT-VERIFIABLE`**: the criterion cannot be executed by a tester; the reason is stated.

The report is stored in `spec.yaml` (one report per spec, replaced on each new run). Its overall status is `FAILED` when any criterion failed, otherwise `PASSED`. `specforce implementation status` shows it.

Archive gate: a `FAILED` report blocks archiving (even with `--force`); a missing report only produces a warning.

## 8. Test-first (RED) tasks

A task whose title carries the exact token `[RED]` (case-sensitive) is a test-first task: it writes a test that is expected to fail until a later `[GREEN]` task implements the behavior.

- When every task finished in a batch is `[RED]`, Specforce skips only the per-task `on_task_finished` hooks and prints a notice naming them, since a failing test suite is expected at that point.
- `on_phase_finished` and `on_all_tasks_finished` hooks still run, even when a `[RED]` task closes the phase.
- A batch containing any task not marked `[RED]` runs all hooks as usual.

The templates do not split tasks into test and code pairs by themselves. To make roadmaps test-first, add an instruction to `tasks` in `config.yaml` (see [Configuration](configuration.md)). From 1.1.0 onward, the token goes at the end of the action-verb title, for example `Create tests for SenderAvatar [RED]`.

## 9. The `.specforce/` folder

The root `.specforce/` folder holds the orchestration state. Apart from the configuration file, it is not meant to be edited by hand:

- **`config.yaml`**: project instructions, context variables and validation hooks (see [Configuration](configuration.md)).
- **`docs/`**: the Constitution and module living specs.
- **`specs/`**: active specifications.
- **`archive/`**: specifications closed by `spf.archive`, the history of the project's technical decisions.
- **`scratch/`**: disposable evidence created by `spf.discovery` (tests, scripts, logs, screenshots). It ignores itself in version control and is treated as stale in later sessions.

---

Maintaining the quality of these artifacts is the best way to ensure the AI produces excellent code.
