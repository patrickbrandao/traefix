# 0032 — Use By unit for OpenTelemetry bytes metrics

- **Status:** aplicada `f037c8ed1`
- **Tipo:** bugfix
- **Prioridade:** baixa
- **Upstream:** traefik/traefik#14464 — commits `5afc9f0c5` (branch v3.8)
- **Aplica limpo:** não (arquivos em conflito: `pkg/observability/metrics/otel.go`, `pkg/observability/metrics/otel_test.go`)
- **Conflito com Traefix:** não

## O que mudou no oficial
Usa a unidade UCUM padronizada `By` (em vez de sem unidade/inconsistente) nas métricas de bytes do OpenTelemetry (`pkg/observability/metrics/otel.go` e `otel_test.go`), alinhando com as convenções semânticas do OTel.

## Impacto no Traefix
- `pkg/observability/metrics/otel.go` e `otel_test.go` têm alterações locais do Traefix (métricas de fingerprint `2a330ab02` e `#14234`/`#14073`).
- Conflito puramente textual; também vale conferir se métricas locais de bytes do Traefix (se houver no OTel) seguem o mesmo padrão `By`.

## Plano de implementação
1. `git cherry-pick -x 5afc9f0c5` e resolver conflitos em `pkg/observability/metrics/otel.go` e `otel_test.go` preservando todas as métricas locais do Traefix.
2. Testes: `go test ./pkg/observability/metrics/...` e `make lint`.

## Critério de pronto
- Métricas OTel de bytes declaradas com unidade `By`; métricas do Traefix preservadas.
- `go test ./pkg/observability/metrics/...` e `make lint` passam.
