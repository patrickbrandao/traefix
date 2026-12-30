# 0022 — Add connections, bytes and duration metrics for TCP routers

- **Status:** aplicada `8f1881351`
- **Tipo:** feature
- **Prioridade:** média
- **Upstream:** traefik/traefik#14379 — commits `ab1ac8cf1` (branch master)
- **Aplica limpo:** não (arquivos em conflito: 15 arquivos em `pkg/observability/metrics/*`, `pkg/middlewares/tcp/metrics/*`, `integration/metrics_test.go`, `docs/content/reference/install-configuration/observability/metrics.md`)
- **Conflito com Traefix:** não (depende de `0018` `#12685`; conflitos textuais com métricas locais)

Depende de `0017` (`#14374`) e `0018` (`#12685`).

## O que mudou no oficial
Expande as métricas de routers TCP introduzidas em `#12685` adicionando contadores de conexões totais, bytes transferidos (in/out) e histograma de duração de conexão em todos os backends (Datadog, InfluxDB2, OTel, Prometheus, StatsD), atualizando `pkg/middlewares/tcp/metrics/metrics.go`, `integration/metrics_test.go` e docs (19 arquivos).

## Impacto no Traefix
- 12 dos 19 arquivos têm alterações locais em `pkg/observability/metrics/` (métricas de fingerprint `2a330ab02`, cluster/malha e `#12073`/`#14073`).
- A maioria dos 15 conflitos detectados no probe decorre de `0018` (`#12685`) ainda não ter sido aplicada.
- Atenção para alinhar com a unidade `By` do OTel na task `0032` (`#14464`).

## Plano de implementação
1. Aplicar `0017` e `0018` antes desta task.
2. `git cherry-pick -x ab1ac8cf1` e resolver eventuais conflitos em `pkg/observability/metrics/` preservando todas as métricas do Traefix.
3. Testes: `go test ./pkg/observability/metrics/... ./pkg/middlewares/tcp/metrics/...` e `make lint`.

## Critério de pronto
- Métricas de conexões, bytes e duração para routers TCP disponíveis em todos os backends sem regressão nas métricas do Traefix.
- Testes unitários de `metrics` e `tcp/metrics` + `make lint` passam.
