---
slug: 20261201-2242-grill-open-context-question
lens: Balanced full-stack
---

# Implementation Roadmap: Grill waves end with an open additional-context question

## 1. Execution Strategy
- Every grill wave holds at most 3 decision questions and always ends with one open free-text question for additional context, in both standard and Adversarial mode (Adversarial: 1 decision question + the open question). An empty answer or "nothing to add" is valid; new information is re-evaluated and may open a new wave. Wording stays tool-neutral: where the interaction tool only allows free text through an "Other" option, the open question offers "Nothing to add" plus "Other".
- `spf-spec` restates the wave size, so it is aligned in the same change to avoid contradicting the grill skill.

## 2. Tasks

### Phase 1: Grill skill and planning skill require the open additional-context question

- [x] T1.1: Create manifest tests for the open additional-context question [RED]

  **Target:** `src/internal/agent/kit_manifests_test.go`

  **Context:** small spec, no requirements document

  **Acceptance Check:**
  `go test ./src/internal/agent/ -run TestGrillOpenContextQuestion` fails because the grill and spec skills do not yet mention the open additional-context question.

---

- [x] T1.2: Modify the grill and spec skills to end every wave with the open question

  **Target:** `src/internal/agent/kit/skills/consultative-grill/SKILL.yaml`, `src/internal/agent/kit/skills/spf-spec/SKILL.yaml`

  **Context:** small spec, no requirements document

  **Constraints:**
  - Add a checklist item to the grill skill; without it the rule is not self-audited at the end of the grill.

  **Acceptance Check:**
  `go test ./src/internal/agent/` passes.
