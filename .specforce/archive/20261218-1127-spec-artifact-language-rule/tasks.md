---
slug: 20261218-1127-spec-artifact-language-rule
lens: Bugfix
---

# Implementation Roadmap: Regra de idioma nos blueprints de especificação

## 1. Execution Strategy
- Definir uma fronteira explícita de idioma nos blueprints de especificação: o esqueleto estrutural parseado pelo CLI (frontmatter, headings fixos, rótulos de campo em negrito, IDs e tokens como `[US-1]`, `[FIX-1]`, `T1.1`, `[RED]`, `### Phase N:`, `## ADDED`/`MODIFIED`/`REMOVED`) permanece literalmente em inglês; toda a prosa redigida pelo agente — incluindo títulos preenchidos, descrições, cenários, fórmulas narrativas de User Story (`AS A / I WANT / SO THAT`) e verbos de ação nos títulos das tarefas — acompanha o idioma da conversa sem misturar idiomas na mesma frase.
- Preservar todos os tokens já validados por `TestKitManifests_LeanReviewableTemplates` e pelos parsers de `src/internal/spec/`.

## 2. Tasks

### Phase 1: Blueprints de spec orientam fronteira de idioma

- [x] T1.1: Modificar o blueprint `spf-spec` para definir a regra de fronteira de idioma

  **Target:** `src/internal/agent/kit/skills/spf-spec/SKILL.yaml`

  **Constraints:**
  - Manter intactas todas as frases verificadas por testes existentes (como `starts with its action verb and ends with the [RED] token`, `at most 3 decision questions` e `open additional-context question`), caso contrário testes de manifesto existentes falham.

  **Acceptance Check:**
  Executar `go test ./src/internal/agent/...` e confirmar que todos os testes de manifesto passam sem regressões.

---

- [x] T1.2: Modificar os templates de requirements e tasks para explicitar adaptação de prosa ao idioma

  **Target:** `src/internal/agent/artifacts/spec/requirements.yaml`, `src/internal/agent/artifacts/spec/tasks.yaml`

  **Constraints:**
  - Em `requirements.yaml`, esclarecer que o padrão de User Story é narrativo e deve ser escrito no idioma do documento sem misturar idiomas, mantendo o exemplo estrutural e todos os marcadores exigidos por `TestKitManifests_LeanReviewableTemplates`.
  - Em `tasks.yaml`, manter os verbos em inglês (`Create`, `Modify`, `Remove`, `Move`, `Rename`) citados como referência de ação (exigidos por `testReadableTasksBlueprint`), explicitando que devem ser traduzidos ao idioma do documento enquanto marcadores estruturais (`### Phase N:`, `T{Phase}.{Task}:`, `[RED]` e rótulos de campo) permanecem em inglês.

  **Acceptance Check:**
  Executar `go test ./src/internal/agent/...` e confirmar que toda a suíte passa sem regressões.
