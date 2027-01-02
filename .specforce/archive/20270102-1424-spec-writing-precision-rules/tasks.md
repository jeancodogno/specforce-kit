---
slug: 20270102-1424-spec-writing-precision-rules
lens: Backend-heavy
---

# Implementation Roadmap: Regras de Precisão Linguística nas Especificações

## 1. Execution Strategy
- As três alterações nos arquivos YAML embutidos em `src/internal/agent/artifacts/spec/` são independentes entre si e podem ser executadas em paralelo, preservando todas as regras numeradas e templates atuais.
- Os textos das `instruction` nos arquivos YAML permanecem em inglês (idioma padrão do kit embutido), deixando explícito que as regras de precisão linguística se aplicam a qualquer idioma usado na especificação.

## 2. Tasks

### Phase 1: Regras de precisão linguística incorporadas aos artefatos de especificação

- [x] T1.1: Modificar as instruções de `requirements.yaml` para exigir precisão linguística

  **Target:** `src/internal/agent/artifacts/spec/requirements.yaml`

  **Context:** [US-1] a, b

  **Parallel With:** T1.2, T1.3

  **Constraints:**
  - Preservar as 5 regras existentes e o bloco `template` intactos; inserir apenas a regra adicional de precisão linguística em `instruction`, pois alterar o template quebraria o formato esperado pelo kit.

  **Acceptance Check:**
  Executar `go test ./src/internal/spec/... ./src/internal/agent/...` e confirmar que `instruction` em `src/internal/agent/artifacts/spec/requirements.yaml` exige voz ativa, frases curtas com uma regra por sentença (alvo <= 25 palavras), consistência terminológica sem sinônimos, ausência de termos vagos e aplicabilidade a qualquer idioma.

---

- [x] T1.2: Modificar as instruções de `design.yaml` para exigir precisão linguística

  **Target:** `src/internal/agent/artifacts/spec/design.yaml`

  **Context:** [US-2] a, b

  **Parallel With:** T1.1, T1.3

  **Constraints:**
  - Preservar as 5 regras existentes e o bloco `template` intactos; adicionar apenas a regra adicional de precisão linguística em `instruction`, pois alterar o template quebraria contratos esperados pelos agentes.

  **Acceptance Check:**
  Executar `go test ./src/internal/spec/... ./src/internal/agent/...` e confirmar que `instruction` em `src/internal/agent/artifacts/spec/design.yaml` exige voz ativa, frases curtas (alvo <= 25 palavras), consistência terminológica com os requisitos, ausência de qualificadores vagos e aplicabilidade a qualquer idioma.

---

- [x] T1.3: Modificar as instruções de `tasks.yaml` para exigir precisão linguística

  **Target:** `src/internal/agent/artifacts/spec/tasks.yaml`

  **Context:** [US-3] a, b

  **Parallel With:** T1.1, T1.2

  **Constraints:**
  - Preservar os marcadores de fase, formato de estado e o bloco `template` intactos; adicionar apenas a regra adicional de precisão linguística em `instruction`, pois alterar marcadores quebraria o parser de tarefas.

  **Acceptance Check:**
  Executar `go test ./src/internal/spec/... ./src/internal/agent/...` e confirmar que `instruction` em `src/internal/agent/artifacts/spec/tasks.yaml` exige modo imperativo, uma ação por instrução, frases curtas (alvo <= 20 palavras), consistência terminológica e ausência de termos vagos.

### Phase 2: Cobertura automatizada validando os artefatos embutidos

- [x] T2.1: Criar teste automatizado para validar as diretrizes de precisão linguística nos artefatos embutidos

  **Target:** `src/internal/agent/spec_artifacts_test.go`

  **Context:** [US-1] a, b · [US-2] a, b · [US-3] a, b

  **Acceptance Check:**
  Executar `go test -v -run TestSpecArtifactsWritingPrecision ./src/internal/agent/...` e confirmar que o teste carrega os 3 artefatos embutidos (`requirements`, `design`, `tasks`) via `spec.NewRegistry` e passa validando a presença das regras de precisão linguística e dos limites de tamanho de frase (25 palavras em requisitos/desenho e 20 palavras em tarefas) em cada `instruction`.
