# 0052 — Redact OpenTelemetry exporter headers

- **Status:** aplicada `1f8758548`
- **Tipo:** segurança
- **Prioridade:** alta
- **Upstream:** traefik/traefik#14564 — commits `975cde80d` (branch v3.7)
- **Aplica limpo:** sim
- **Conflito com Traefix:** não

## O que mudou no oficial
Adiciona a tag struct `loggable:"false"` ao campo `Headers` em `OTelGRPC` e `OTelHTTP` (`pkg/observability/types/otel.go`), impedindo o vazamento de tokens/credenciais de exportadores OTLP (tracing, metrics, logs e access logs) no log `Static configuration loaded`. Atualiza `pkg/redactor/testdata/secured-static-config.json`.

## Impacto no Traefix
- Aplica **limpo**!
- Complementa a task `0007` (`7cb758e39`) e `pkg/redactor/redactor_fingerprint_test.go` (que já protege os segredos de `cluster`, `forwardAuth.requestHeaders` e exportação de fingerprint).

## Plano de implementação
1. `git cherry-pick -x 975cde80d`
2. Testes: `go test ./pkg/redactor/... ./pkg/observability/...` e `make lint`.

## Critério de pronto
- `Headers` de `OTelGRPC` e `OTelHTTP` marcados com `loggable:"false"` e redigidos como `xxxx` em `RemoveCredentials`/`Anonymize`.
- `go test ./pkg/redactor/... ./pkg/observability/...` e `make lint` passam.
