# 0038 — Support TLS options on BackendTLSPolicy

- **Status:** aplicada `57dc38310`
- **Tipo:** feature
- **Prioridade:** baixa
- **Upstream:** traefik/traefik#14532 — commits `0bdbad9c4` (branch v3.7)
- **Aplica limpo:** não (arquivos em conflito: `docs/content/migrate/v3.md`, `pkg/provider/kubernetes/gateway/kubernetes_test.go`)
- **Conflito com Traefix:** não (depende de `0034` `#14468` e `0035` `#14504`)

Depende de `0034` (`#14468`) e `0035` (`#14504`).

## O que mudou no oficial
Permite aplicar opções TLS configuradas no `BackendTLSPolicy` do provider Kubernetes Gateway API (`pkg/provider/kubernetes/gateway/httproute.go`, `kubernetes.go`, `kubernetes_test.go`, fixture `with_backend_tls_policy_options.yml` e docs).

## Impacto no Traefix
- Os arquivos do Gateway API foram tocados pelas tasks `0010` (`8618f77ba`) e `0012` (`48bb2caec`).
- Sem conflito conceitual com recursos locais do Traefix; precisa ser aplicada após `0034` e `0035` para que os campos de opções TLS em `ServersTransport`/`ServersTransportTCP` existam.

## Plano de implementação
1. Aplicar `0034` e `0035` antes desta task.
2. `git cherry-pick -x 0bdbad9c4` e resolver conflitos em `docs/content/migrate/v3.md` e `pkg/provider/kubernetes/gateway/kubernetes_test.go`.
3. Testes: `go test ./pkg/provider/kubernetes/gateway/...` e `make lint`.

## Critério de pronto
- `BackendTLSPolicy` propaga opções TLS para os transports gerados.
- `go test ./pkg/provider/kubernetes/gateway/...` e `make lint` passam.
