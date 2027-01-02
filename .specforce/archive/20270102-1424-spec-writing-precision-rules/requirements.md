---
slug: 20270102-1424-spec-writing-precision-rules
lens: Backend-heavy
---

# Feature: Regras de Precisão Linguística nas Especificações

## 0. Review Brief
- **Changes:**
  - As instruções de geração de requisitos, desenho técnico e tarefas passam a exigir escrita clara, direta e sem ambiguidade.
  - As regras aplicam princípios leves inspirados no padrão de inglês técnico simplificado sem restringir o idioma das especificações.
- **Decisions:**
  - Aplicar as regras exclusivamente nos três artefatos de especificação, mantendo intactos os artefatos da Constituição e a documentação externa.
  - Adotar limite alvo de até 25 palavras para frases descritivas (requisitos e desenho) e até 20 palavras para passos de ação (tarefas), evitando verbosidade de LLMs.
- **Review closely:** US-1.a, US-2.a, US-3.a

## 1. Context
Especificações geradas com linguagem vaga, voz passiva ou sinônimos inconsistentes aumentam a ambiguidade para revisores humanos e geram implementações imprevisíveis por agentes de inteligência artificial. Incorporar regras enxutas e agnósticas de idioma diretamente nas instruções de geração dos artefatos de especificação eleva a clareza e a verificabilidade sem adicionar burocracia ao fluxo.

## 2. Out of Scope (Anti-Goals)
- Não impor o dicionário fechado em inglês nem o conjunto completo de regras do padrão ASD-STE100.
- Não alterar os artefatos da Constituição do projeto, incluindo o documento de padrões de engenharia.
- Não alterar a documentação externa do projeto nem introduzir linters externos de texto ou novos hooks de validação.

## 3. Requirements

### [US-1] Precisão linguística na geração de requisitos
COMO arquiteto responsável pela revisão de especificações, QUERO que as instruções de geração de requisitos exijam escrita direta e não ambígua, PARA QUE critérios de aceite e regras de negócio tenham interpretação única.
- **a.** Ao gerar um documento de requisitos → as instruções exigem voz ativa, frases curtas com uma regra por sentença e limite alvo de até 25 palavras para frases descritivas, consistência terminológica sem sinônimos para o mesmo conceito de domínio e proibição de termos vagos ou não verificáveis.
- **b.** Ao gerar requisitos em qualquer idioma → as regras de precisão continuam aplicáveis sem exigir vocabulário fechado em inglês.

### [US-2] Precisão linguística na geração de desenho técnico
COMO arquiteto responsável pela revisão técnica, QUERO que as instruções de geração de desenho técnico exijam linguagem objetiva e consistente, PARA QUE contratos, responsabilidades e fluxos não admitam múltiplas interpretações.
- **a.** Ao gerar um documento de desenho técnico → as instruções exigem voz ativa, frases curtas com uma definição por sentença e limite alvo de até 25 palavras para frases descritivas, terminologia idêntica à dos requisitos e proibição de qualificadores vagos.
- **b.** Ao gerar desenho técnico sem alterar a estrutura existente → todas as regras estruturais e condicionais anteriores permanecem preservadas.

### [US-3] Precisão linguística na geração do roteiro de tarefas
COMO revisor do plano de execução, QUERO que as instruções de geração de tarefas exijam comandos curtos e imperativos, PARA QUE cada passo do roteiro seja atômico e verificável sem ambiguidade.
- **a.** Ao gerar um roteiro de tarefas → as instruções exigem modo imperativo, uma ação por instrução, frases curtas com limite alvo de até 20 palavras por passo de ação, consistência terminológica com os artefatos anteriores e critérios de verificação livres de termos vagos.
- **b.** Ao gerar o roteiro de tarefas sem alterar o formato esperado → os marcadores de fase, estado e rastreabilidade anteriores permanecem preservados.

## 4. General Rules
- **Domain:** As regras de precisão linguística devem ser concisas, agnósticas de idioma e aditivas em relação às diretrizes já existentes de cada artefato de especificação, sem alterar a estrutura dos templates.
