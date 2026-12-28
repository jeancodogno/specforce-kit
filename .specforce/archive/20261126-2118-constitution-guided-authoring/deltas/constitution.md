# Delta: constitution
## ADDED
- `[NEW:not-applicable]` A core constitution document MAY be marked not applicable by a frontmatter mark that carries a required reason. Such a document counts as resolved, while a mark without a reason does not. The not-applicable state is shown separately from present and missing, and a not-applicable document is replaced by a full document when the owner later requests it.
- `[NEW:guided-authoring]` Constitution blueprints MUST direct the agent to guide the owner instead of inventing. Each undecided point is presented with options, trade-offs and a recommendation, and values only the owner can know are asked for, never asserted. Deferred points are left out of the body and listed under Open Decisions with their reason. Questions come in themed waves of at most four. On an existing codebase, the artifact's scan checklist runs first and its findings are presented for confirmation.
- `[NEW:design-md-uiux]` The UI/UX document MUST be compatible with the public DESIGN.md format: named design tokens, the canonical section order, and sections omitted per product surface with their reason. It is extended with interaction patterns, anti-generic rules and one owner-chosen signature decision. Old-format documents stay valid and are migrated only on owner-approved update.
### [NEW:us-not-applicable] Not-Applicable Constitution Document
- **Scenario:** Backend-only project
  - **GIVEN** a project with no user interface
  - **WHEN** the owner confirms the agent's proposal to mark UI/UX not applicable
  - **THEN** the document holds only the mark and its reason, and status counts it as resolved and shows it as not applicable.
- **Scenario:** Feature touches a not-applicable domain
  - **GIVEN** UI/UX marked not applicable
  - **WHEN** planning or implementation touches a user interface
  - **THEN** the agent stops and recommends creating the UI/UX document first.
## MODIFIED
## REMOVED
