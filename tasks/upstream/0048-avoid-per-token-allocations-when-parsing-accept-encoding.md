# 0048 — Avoid per-token allocations when parsing Accept-Encoding

- **Status:** aplicada `321940805`
- **Tipo:** refactor
- **Prioridade:** baixa
- **Upstream:** traefik/traefik#14414 — commits `c1ddad81f` (branch v3.7)
- **Aplica limpo:** não (arquivos em conflito: `docs/content/migrate/v3.md`)
- **Conflito com Traefix:** não (código Go aplica limpo)

## O que mudou no oficial
Otimiza o parser de `Accept-Encoding` no middleware de compressão (`pkg/middlewares/compress/acceptencoding.go` e `acceptencoding_test.go`) para eliminar alocações por token, reduzindo pressão de GC no hot path HTTP. Atualiza `docs/content/migrate/v3.md`.

## Impacto no Traefix
- Os arquivos Go (`acceptencoding.go` e `acceptencoding_test.go`) aplicam **limpo**, sem qualquer alteração local no Traefix; apenas `docs/content/migrate/v3.md` entra em conflito.
- Boa sinergia de performance/memória com o cache HTTP e com a task `0015` (limite de memória Brotli).

## Plano de implementação
1. `git cherry-pick -x c1ddad81f` e resolver o conflito em `docs/content/migrate/v3.md`.
2. Testes: `go test -race ./pkg/middlewares/compress/...` e `make lint`.

## Critério de pronto
- Parser de `Accept-Encoding` otimizado sem regressão na negociação de encoding.
- `go test -race ./pkg/middlewares/compress/...` e `make lint` passam.
