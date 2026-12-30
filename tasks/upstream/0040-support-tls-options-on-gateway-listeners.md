# 0040 — Support TLS options on Gateway listeners

- **Status:** aplicada `c5916922a`
- **Tipo:** feature
- **Prioridade:** baixa
- **Upstream:** traefik/traefik#14539 — commits `6ea4403c0` (branch v3.8)
- **Aplica limpo:** não (arquivos em conflito: `docs/content/migrate/v3.md`, `docs/content/reference/routing-configuration/kubernetes/gateway-api.md`, `pkg/provider/kubernetes/gateway/kubernetes.go`)
- **Conflito com Traefix:** não

## O que mudou no oficial
Suporta `options` TLS nos listeners de `Gateway` (Kubernetes Gateway API), incluindo `TLSRoute`, com fixture `with_listener_tls_options.yml`, testes em `kubernetes_test.go` e documentação (`gateway-api.md`, `migrate/v3.md`).

## Impacto no Traefix
- `pkg/provider/kubernetes/gateway/kubernetes.go` e docs foram modificados pelas tasks `0009`, `0010` e `0012` (`48bb2caec`, listener filters).
- Sem conflito conceitual com recursos locais do Traefix; aplicar após `0038` (`#14532`) mantém a sequência natural do arquivo `kubernetes.go`.

## Plano de implementação
1. `git cherry-pick -x 6ea4403c0` (preferencialmente após `0038`) e resolver os conflitos em `pkg/provider/kubernetes/gateway/kubernetes.go`, `gateway-api.md` e `migrate/v3.md`.
2. Testes: `go test ./pkg/provider/kubernetes/gateway/...` e `make lint`.

## Critério de pronto
- Opções TLS em Gateway listeners aplicadas corretamente; filtros de listener da task `0012` preservados.
- `go test ./pkg/provider/kubernetes/gateway/...` e `make lint` passam.
