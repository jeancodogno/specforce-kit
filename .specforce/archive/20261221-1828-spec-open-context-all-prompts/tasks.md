---
slug: 20261221-1828-spec-open-context-all-prompts
lens: Backend-heavy
---

# Implementation Roadmap: Pergunta aberta de contexto adicional em todos os prompts do spf.spec

## 1. Execution Strategy
- O blueprint `consultative-grill` e o passo de ondas do `spf-spec` já exigem encerrar ondas de entrevista com uma pergunta aberta de informações adicionais. Esta mudança generaliza a regra no `spf-spec` para qualquer pergunta ou confirmação feita ao usuário: confirmação de turno único em specs `small`, ondas do grill, parada por ambiguidade durante a redação de artefatos e escalação humana na auditoria de coerência.
- O comportamento da pergunta aberta permanece neutro em relação à ferramenta de interação: aceitar resposta vazia ou "Nothing to add" (oferecendo "Nothing to add" mais "Other" quando o texto livre depender de "Other") e reavaliar qualquer informação nova antes de prosseguir.
- O blueprint `spf-discovery` não é alterado nesta mudança.

## 2. Tasks

### Phase 1: Blueprint spf-spec exige pergunta aberta de contexto adicional em todos os pontos de pergunta

- [x] T1.1: Criar teste de manifesto para a pergunta aberta em todos os prompts do spf-spec [RED]

  **Target:** `src/internal/agent/kit_manifests_test.go`

  **Context:** Spec small sem documento de requisitos

  **Acceptance Check:**
  `go test ./src/internal/agent/ -run TestGrillOpenContextQuestion` falha porque o `spf-spec` ainda restringe a pergunta aberta de contexto adicional apenas às ondas do grill, sem cobrir confirmação de specs `small`, parada por ambiguidade e escalação humana.

---

- [x] T1.2: Modificar o blueprint spf-spec para exigir a pergunta aberta de contexto adicional em qualquer pergunta ou confirmação ao usuário

  **Target:** `src/internal/agent/kit/skills/spf-spec/SKILL.yaml`

  **Context:** Spec small sem documento de requisitos

  **Constraints:**
  - Manter o arquivo com no máximo 155 linhas; o teste de manifesto existente falha se o limite for ultrapassado (o arquivo atual tem 151 linhas).
  - Preservar intactas as frases verificadas pelos testes de manifesto existentes (como a descrição de ondas com no máximo 3 perguntas de decisão, a aprovação por onda, os critérios de tamanho e o marcador de tarefas RED), pois alterações nesses trechos quebram a suíte de manifestos.

  **Acceptance Check:**
  `go test ./src/internal/agent/` passa integralmente.
