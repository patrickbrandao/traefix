# 0017 — Fix open connections gauge with StatsD and InfluxDB2

- **Status:** aplicada `914b28013`
- **Tipo:** bugfix
- **Prioridade:** baixa
- **Upstream:** traefik/traefik#14374 — commits `c31dc61bf` (branch v3.8)
- **Aplica limpo:** não (arquivos em conflito: `pkg/observability/metrics/statsd.go`)
- **Conflito com Traefix:** não

## O que mudou no oficial
Corrige o cálculo e envio do gauge de conexões abertas (`open_connections`) nos backends de métricas StatsD e InfluxDB2, adicionando um wrapper de gauge (`pkg/observability/metrics/gauge.go` e `gauge_test.go`) e atualizando `statsd.go`, `influxdb2.go`, testes e `docs/content/reference/install-configuration/observability/metrics.md`.

## Impacto no Traefix
- `pkg/observability/metrics/statsd.go` e `influxdb2.go` foram alterados localmente pelo Traefix na fase 1 do fingerprint (`2a330ab02`, métricas de fingerprint no entrypoint) e pelo import `#12073` (`d06c73b0f`, extração de headers de resposta como labels).
- O conflito em `statsd.go` é apenas de contexto próximo às declarações de métricas; não há conflito funcional com as métricas do Traefix.
- Nota: esta task deve ser aplicada **antes** de `0018` (`#12685`) e `0022` (`#14379`), que ampliam os registries de métricas para routers TCP.

## Plano de implementação
1. `git cherry-pick -x c31dc61bf` e resolver o conflito em `pkg/observability/metrics/statsd.go` mantendo intactas as métricas locais de fingerprint e labels extras.
2. Conferir `influxdb2.go` e `docs/content/reference/install-configuration/observability/metrics.md`.
3. Testes: `go test ./pkg/observability/metrics/...` e `make lint`.

## Critério de pronto
- Gauge `open_connections` funcionando corretamente em StatsD e InfluxDB2 sem afetar métricas de fingerprint do Traefix.
- `go test ./pkg/observability/metrics/...` e `make lint` passam.
