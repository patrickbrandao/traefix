# 0051 — Do not share entryPoint middlewares across routers

- **Status:** aplicada `a0ffbc582`
- **Tipo:** bugfix
- **Prioridade:** alta
- **Upstream:** traefik/traefik#14481 — commits `36a4feeda` (branch v3.8)
- **Aplica limpo:** não (arquivos em conflito: `pkg/server/aggregator_test.go`)
- **Conflito com Traefix:** não (`pkg/server/aggregator.go` aplica limpo!)

Relacionada a `0023` (`#14421`, que corrige compartilhamento análogo de `m.TLS` na linha acima).

## O que mudou no oficial
Em `pkg/server/aggregator.go` (`applyModel`), troca `cp.Middlewares = append(m.Middlewares, cp.Middlewares...)` por `cp.Middlewares = slices.Concat(m.Middlewares, cp.Middlewares)`. Quando `m.Middlewares` tinha capacidade extra no backing array, `append` reutilizava o mesmo array subjacente entre routers do mesmo `entryPoint`, fazendo um router sobrescrever os middlewares de outro (incluindo middlewares de segurança como auth/WAF/rateLimit!). Adiciona teste em `pkg/server/aggregator_test.go`.

## Impacto no Traefix
- Bug de alta gravidade para o Traefix também (especialmente quando middlewares de entryPoint como WAF Coraza, forwardAuth ou cache HTTP são combinados com middlewares por router).
- `pkg/server/aggregator.go` aplica limpo; apenas `pkg/server/aggregator_test.go` conflita por causa dos testes da task `0010` (`8618f77ba`) e de `0023` (`#14421`).

## Plano de implementação
1. Aplicar `0023` (`#14421`) antes ou junto com esta task.
2. `git cherry-pick -x 36a4feeda` e resolver o conflito em `pkg/server/aggregator_test.go`.
3. Testes: `go test -race ./pkg/server/...` e `make lint`.

## Critério de pronto
- `applyModel` usa `slices.Concat(m.Middlewares, cp.Middlewares)` sem reutilização do backing array entre routers.
- `go test -race ./pkg/server/...` e `make lint` passam.
