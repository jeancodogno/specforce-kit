---
slug: 20261221-2226-bump-go-1-26-12
lens: Bugfix
---

# Implementation Roadmap: Atualizar Go para 1.26.12 e unificar versão no CI via `go.mod`

## 1. Execution Strategy
- Atualizar a diretiva `go` em `go.mod` para `1.26.12` para corrigir as vulnerabilidades da stdlib `net/http` (`GO-2026-7052`, `GO-2026-7051`, `GO-2026-7049`) reportadas pelo `govulncheck`.
- Substituir `go-version: "1.26.11"` por `go-version-file: go.mod` em todos os passos `actions/setup-go@v5` de `.github/workflows/ci.yml` e `.github/workflows/release.yml`, tornando `go.mod` a fonte única de verdade da toolchain.

## 2. Tasks

### Phase 1: Toolchain atualizada para Go 1.26.12 e CI alinhado ao `go.mod`

- [x] T1.1: Modificar `go.mod` para exigir Go 1.26.12

  **Target:** `go.mod`

  **Constraints:**
  - Alterar apenas a diretiva `go` para `1.26.12` sem modificar dependências desnecessariamente, evitando churn em `go.sum`.

  **Acceptance Check:**
  Executar `grep -q '^go 1.26.12$' go.mod && GOTOOLCHAIN=go1.26.12 $(go env GOPATH)/bin/govulncheck ./...` (ou `make security`) e confirmar zero vulnerabilidades chamadas na stdlib.

---

- [x] T1.2: Modificar os workflows de CI e release para ler a versão do Go a partir de `go.mod`

  **Target:** `.github/workflows/ci.yml`, `.github/workflows/release.yml`

  **Constraints:**
  - Trocar apenas `go-version: "1.26.11"` por `go-version-file: go.mod` em cada passo `actions/setup-go@v5` (4 em `ci.yml`, 2 em `release.yml`), preservando `cache: true` e todas as demais configurações dos workflows.

  **Acceptance Check:**
  Confirmar que `grep -c 'go-version-file: go.mod' .github/workflows/ci.yml` retorna `4`, `grep -c 'go-version-file: go.mod' .github/workflows/release.yml` retorna `2`, `git grep '1\.26\.11' -- go.mod .github/` não retorna nada, e `GOTOOLCHAIN=go1.26.12 go test ./...` passa.
