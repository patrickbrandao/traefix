# 0018 — Add open connections metrics for TCP routers

- **Status:** aplicada `af2853344`
- **Tipo:** feature
- **Prioridade:** média
- **Upstream:** traefik/traefik#12685 — commits `8fcaa7cda` (branch master)
- **Aplica limpo:** não (arquivos em conflito: `pkg/observability/metrics/datadog.go`, `pkg/observability/metrics/influxdb2.go`, `pkg/observability/metrics/metrics.go`, `pkg/observability/metrics/otel.go`, `pkg/observability/metrics/prometheus.go`, `pkg/observability/metrics/prometheus_test.go`, `pkg/observability/metrics/statsd.go`, `pkg/server/middleware/observability.go`, `pkg/server/router/tcp/manager.go`, `pkg/server/routerfactory.go`)
- **Conflito com Traefix:** não (conflitos textuais por alterações locais em métricas, malha TCP e `cmd/traefik/traefik.go`)

Corresponde à task pendente `tasks/upstream-prs/12685-add-router-level-open-connections-metric-for-tcp-routers.md`. Depende de `0017` (`#14374`) e é pré-requisito de `0022` (`#14379`).

## O que mudou no oficial
Adiciona métrica de conexões abertas por router TCP (`traefik_router_open_connections` / equivalente em Datadog, InfluxDB2, OTel, Prometheus e StatsD), novo middleware TCP de métricas (`pkg/middlewares/tcp/metrics/`), wiring em `pkg/server/middleware/observability.go`, `pkg/server/router/tcp/manager.go`, `pkg/server/routerfactory.go` e `cmd/traefik/traefik.go`, além de testes de integração e documentação (25 arquivos).

## Impacto no Traefix
- 18 dos 25 arquivos têm alterações locais do Traefix:
  - Todos os backends em `pkg/observability/metrics/` contêm as métricas de fingerprint (`2a330ab02`), métricas de cluster/malha e labels customizadas (`#12073`, `#14073`).
  - `pkg/server/router/tcp/manager.go` e `pkg/server/routerfactory.go` contêm o roteamento da malha TCP (`e676035b6`, `bed4ffe2a`).
  - `cmd/traefik/traefik.go` possui inicialização de cluster/malha, cache HTTP, Coraza e prefixos de label (`traefix`/`traefik`).
- É preciso garantir que o middleware TCP de métricas não interfira no encaminhamento de conexões TCP pela malha nem remova nenhuma métrica de fingerprint/cluster.

## Plano de implementação
1. Aplicar `0017` antes desta task.
2. `git cherry-pick -x 8fcaa7cda` e resolver conflitos nos arquivos de `pkg/observability/metrics/` mantendo todas as interfaces e métricas locais do Traefix (fingerprint, cluster, malha, response headers).
3. Resolver conflitos em `pkg/server/router/tcp/manager.go`, `pkg/server/routerfactory.go`, `pkg/server/middleware/observability.go` e `cmd/traefik/traefik.go` preservando o encadeamento da malha TCP.
4. Testes: `go test ./pkg/observability/metrics/... ./pkg/middlewares/tcp/metrics/... ./pkg/server/router/tcp/...` e `make lint`.
5. Marcar `tasks/upstream-prs/12685-add-router-level-open-connections-metric-for-tcp-routers.md` como absorvida.

## Critério de pronto
- Métrica de conexões abertas em routers TCP ativa em todos os backends de métricas sem regressão nas métricas locais e na malha TCP.
- Testes unitários de métricas e routers TCP + `make lint` passam.
