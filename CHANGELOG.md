# Changelog

All notable changes to Specforce Kit are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.2.0] - 2026-12-28

Leaner Constitution and module living specs, guided authoring with lean review, open additional-context questions in planning prompts, and security hardening. Earlier constitutions, modules and specs stay valid, and nothing needs to be migrated.

### Added

- **Guided Constitution authoring and lean review:** `spf.constitution` scans existing codebases with `path:line` evidence before interviewing you in short waves, records deferred items under `## Open Decisions`, supports marking irrelevant documents as `status: not_applicable` (checked by `spf.spec` and `spf.implement`), and introduces a lean review mode that proposes Keep / Shrink / Remove changes across core documents and modules.
- **Open additional-context question in planning:** every `consultative-grill` wave (up to 3 decision questions) and every `spf.spec` confirmation, ambiguity halt or escalation prompt now ends with an open question where you can add extra context before proceeding.
- **Failed task checkbox mark:** `tasks.md` supports `[!]` to mark failed tasks directly in the checklist.

### Changed

- **Lean Constitution and module living specs:** Constitution blueprints keep only project decisions that pass the decision filter, leave generic boilerplate as opt-in blocks, and use the `DESIGN.md` format for `ui-ux.md`. Module living specs use a leaner shape (`Scope`, `Invariants`, `Contracts`, `Decisions`, optional `Pitfalls`), and module deltas add rule blocks only (legacy modules with use cases keep working and migrate when touched at archive time).
- **Pruning archive:** `spf.archive` defaults to `"None required"` for the Constitution and proposes condensing or removing obsolete, duplicated or generic content in touched documents, applying changes only after confirmation.
- **Leaner bug and spec templates:** `bug-requirements` and `bug-design` replace line-number references, code snippets and redundant regression strategies with `file -> symbol` locations and concise impact/risk notes.

### Fixed

- **Language boundary in spec blueprints:** spec templates keep structural headings, field labels and tokens in English while writing authored prose in the conversation's language without mixing languages in the same sentence.
- **Scoped applicability reads:** constitution applicability checks now resolve paths through `SecurePath` and `os.OpenRoot`.
- **Security and toolchain updates:** upgraded Go to `1.26.12`, patched Go module CVEs (`golang.org/x/mod`, `golang.org/x/text`, `golang.org/x/sys`), and hardened the CI and release security pipelines.

## [1.1.0] - 2026-11-23

Leaner specifications that are faster to review. Specs written with earlier versions stay valid, and nothing needs to be migrated.

### Changed

- **Requirements are shorter and open with a Review Brief:** what changes, the decisions taken and what to review closely, in about 8 lines.
  - Each user story has lettered one-line scenarios (`a.` situation → result), which tasks cite as `US-1.a`.
  - Rules that apply to the whole feature are stated once under General Rules.
  - The per-requirement UI/UX and non-functional blocks are gone, and so are the mandatory performance tag and the mandatory edge case per requirement.
- **Bug requirements** gain the same Review Brief and one-line regression scenarios. Evidence, reproduction steps and root cause stay mandatory.
- **Tasks are easier to scan:**
  - Titles start with an action verb (Create, Modify, Remove, Move or Rename) and state the outcome.
  - Phases are named after what they deliver.
  - Fields are separate paragraphs indented under the task, and tasks of a phase are separated by `---`.
  - Requirement links cite scenario letters (`[US-1] a, b · [US-2] c`).
- **Constraints are leaner:**
  - Each constraint says what goes wrong if it is ignored.
  - Repeated requirements, repeats of another task's constraint, the obvious implementation and data contracts are left out.
  - Decisions that apply to several tasks live once in the Execution Strategy, which no longer asks for an ordering narrative.
- **Test-first is now opt-in:** the templates no longer split tasks into test and code pairs by themselves. Projects that want pairs keep asking for them in `config.yaml`. The `[RED]` token now goes at the end of the action-verb title (`Create tests for SenderAvatar [RED]`).
- **Requirement links must start their line:** the coverage audit only counts a requirement link that starts its line, ignoring indentation. A `**Context:**` written inside a bullet or in the middle of a line no longer counts.
- **Check your `config.yaml` instructions:** project instructions are added on top of the new templates. An instruction that asks for GIVEN/WHEN/THEN scenarios or per-requirement UI/UX blocks brings back the verbosity the new templates remove, so review your `instructions:` after upgrading.

### Fixed

- The coverage audit recognizes every requirement cited in a task's `**Context:**` line, not only the first one.

## [1.0.0] - 2026-11-21

The first stable release. It summarizes everything that changed since `0.2.x`, including the `1.0.0` alpha and beta pre-releases.

### Added

- **Native skills** for every supported tool: `spf.discovery`, `spf.spec`, `spf.constitution`, `spf.implement` and `spf.archive`, plus `consultative-grill`, an internal helper used by `spf.spec` during planning.
- **Cursor** support (skills installed in `.cursor/`).
- **Tiered spec sizes** (`small`, `medium`, `large`, `complex`) that decide which artifacts a spec needs, with `specforce spec resize` to change the size of an existing spec.
- **Module deltas:** `medium` and larger specs declare their impact on the module living specs before implementation, and archiving verifies that the modules reflect the delta.
- **Independent QA:** after implementation, a tester that implemented no task checks every acceptance criterion; a failed verdict blocks archiving.
- **Background auto-update:** at most one detached check every 6 hours for interactive commands. Native binaries are verified against the release checksum before they are swapped in; npm installs install the exact new version of their own channel. Agent commands are never disturbed. Existing installs of the published pre-releases (`1.0.0-alpha.x`, `1.0.0-beta.1` to `1.0.0-beta.3`) still use the previous updater and move to 1.0.0 automatically.
- **Stable release notice:** from 1.0.0 onward, npm pre-release users (for example on `1.1.0-beta.1`) stay on their channel and are told once per stable version that a stable release is available, with the command to switch. Nothing is installed automatically.
- **npm provenance:** every published npm package carries a provenance attestation.

### Changed

- Slash commands and subagent definitions are replaced by the native skills above. Ask for a skill by name in your agent's chat (for example "use spf.spec to plan csv-export") instead of the old `/spf:spec` style commands.
- `specforce init` detects assets left by older versions (legacy commands, agents, workflows and the `.gemini/` folder) and asks before removing them.
- Lessons learned and architectural precedents now live in the module living specs (`.specforce/docs/modules/`), updated during archival.
- Pre-releases are published to their own npm channel and marked as pre-release on GitHub, so native installs follow stable releases only. This applies from 1.0.0 onward; the published pre-releases are moved to 1.0.0 automatically.

### Removed

- The project memorial (`.specforce/docs/memorial.md` in `0.2.x`, `.specforce/memorial/` in the early `1.0.0` alphas), replaced by the module living specs.
- Gemini CLI support.
- The `commands/` slash command and `agents/` subagent definitions of `0.2.x`.

### Migrating from 0.2.x

1. In your terminal: update the CLI with `npm install -g @jeancodogno/specforce-kit@latest`, or download the native binary from the releases page.
2. In your terminal, in each project: run `specforce init` again. It installs the skills for your tools, detects the legacy assets of `0.2.x` and asks before removing them.
3. In your agent's chat: invoke skills by name instead of the old slash commands, for example "use spf.discovery to investigate why the CSV export drops the header row". The exact syntax per tool is in [Invoking skills](docs/en/supported-tools.md#invoking-skills).
4. If you used Gemini CLI, pick another [supported tool](docs/en/supported-tools.md); your Constitution and specs in `.specforce/` stay valid.
5. `.specforce/docs/memorial.md` is no longer read. Move any lesson you want to keep into the relevant module living spec in `.specforce/docs/modules/`, then delete the file.

## Older versions

For versions before 1.0.0, see the [GitHub releases](https://github.com/jeancodogno/specforce-kit/releases).

[1.2.0]: https://github.com/jeancodogno/specforce-kit/releases/tag/v1.2.0
[1.1.0]: https://github.com/jeancodogno/specforce-kit/releases/tag/v1.1.0
[1.0.0]: https://github.com/jeancodogno/specforce-kit/releases/tag/v1.0.0
