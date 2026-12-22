---
slug: 20261221-2137-fix-constitution-gosec-g304
lens: Backend-heavy
---

# Implementation Roadmap: Corrigir alerta gosec G304 na leitura de aplicabilidade da constituição

## 1. Execution Strategy
- A leitura de aplicabilidade de artefatos em `src/internal/constitution/status.go` atualmente monta o caminho com junção direta e abre o arquivo sem confinamento ao diretório raiz do projeto, disparando o alerta `G304 (CWE-22)` no `gosec` e violando a regra de resolução segura de caminhos em `.specforce/docs/security.md`.
- A correção valida o caminho de cada artefato com o resolver centralizado `core.SecurePath` e abre o arquivo escopado ao diretório raiz do projeto via `os.OpenRoot`, eliminando o alerta `G304` nativamente sem suprimir o linter com `#nosec`.

## 2. Tasks

### Phase 1: Leitura de aplicabilidade da constituição confinada ao diretório raiz sem alerta G304

- [x] T1.1: Criar teste de regressão para rejeição de caminho fora da raiz em GetStatus [RED]

  **Target:** `src/internal/constitution/status_test.go`

  **Context:** Spec small de correção de bug sem documento de requisitos

  **Acceptance Check:**
  `go test -count=1 ./src/internal/constitution/` falha antes da correção porque um artefato com caminho escapando de `projectRoot` ainda é aberto e marcado como existente/não aplicável.

---

- [x] T1.2: Modificar GetStatus e a leitura de aplicabilidade para validar com core.SecurePath e abrir arquivos via os.OpenRoot

  **Target:** `src/internal/constitution/status.go`

  **Context:** Spec small de correção de bug sem documento de requisitos

  **Constraints:**
  - Não usar diretiva de supressão `#nosec` para silenciar o alerta; a abertura do arquivo deve permanecer escopada ao diretório raiz via `os.OpenRoot` para eliminar o `G304` na origem.
  - Garantir que caminhos relativos válidos da constituição continuem sendo resolvidos corretamente em sistemas Unix e Windows, pois falhas de normalização de caminho quebram os testes existentes de status da constituição.

  **Acceptance Check:**
  `go test -count=1 ./src/internal/constitution/ && make security` passa com código de saída 0 e zero alertas no `gosec`.
