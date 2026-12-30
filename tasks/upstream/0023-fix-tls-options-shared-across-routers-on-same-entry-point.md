# 0023 — Fix TLS options shared across routers on the same entry point

- **Status:** aplicada `a0ffbc582`
- **Tipo:** segurança
- **Prioridade:** alta
- **Upstream:** traefik/traefik#14421 — commits `2a68f5a67` (branch v2.11)
- **Aplica limpo:** não (arquivos em conflito: `pkg/server/aggregator.go`)
- **Conflito com Traefix:** não

## O que mudou no oficial
Em `pkg/server/aggregator.go` (`applyModel`), quando um router herda `m.TLS` do modelo do entryPoint (`cp.TLS == nil`), passa a fazer `cp.TLS = m.TLS.DeepCopy()` em vez de copiar o ponteiro `m.TLS`. Sem o `DeepCopy()`, a resolução de opções TLS de um router mutava a struct compartilhada, vazando ou sobrescrevendo opções TLS (como mTLS/certResolver/options) para outros routers do mesmo entryPoint. Adiciona teste em `pkg/server/aggregator_test.go`.

## Impacto no Traefix
- `pkg/server/aggregator.go` e `aggregator_test.go` foram tocados pela task `0010` (`8618f77ba`). O conflito é apenas de linha/contexto na cópia do `applyModel` (no v3 está na linha ~376).
- Correção crítica de isolamento de TLS entre routers; nenhuma decisão local do Traefix conflita.
- Relacionada a `0051` (`#14481`), que corrige compartilhamento análogo de `m.Middlewares` logo abaixo no mesmo bloco.

## Plano de implementação
1. Aplicar manualmente o `DeepCopy()` em `pkg/server/aggregator.go` (`cp.TLS = m.TLS.DeepCopy()`) e o caso de teste de `2a68f5a67` em `pkg/server/aggregator_test.go` (ou `git cherry-pick -x 2a68f5a67` resolvendo o hunk de contexto).
2. Conferir se a mesma proteção se aplica a routers da malha que passam por `applyModel`.
3. Testes: `go test -race ./pkg/server/...` e `make lint`.

## Critério de pronto
- Routers que herdam TLS do entryPoint recebem `DeepCopy()` independente.
- `go test -race ./pkg/server/...` e `make lint` passam.
