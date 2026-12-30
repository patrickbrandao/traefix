# 0034 — Add TLS options to servers transport

- **Status:** aplicada `bae59518b`
- **Tipo:** feature
- **Prioridade:** média
- **Upstream:** traefik/traefik#14468 — commits `703146d16` (branch v2.11); versão v3 resolvida no merge `f7f13ffce`
- **Aplica limpo:** não (31 arquivos em conflito no commit v2.11, incluindo CRDs, `pkg/config/dynamic/http_config.go`, `pkg/config/static/static_config.go`, `pkg/server/service/transport.go`, `pkg/tls/tlsmanager.go` e docs)
- **Conflito com Traefix:** não (conflitos são por base v2.11 + alterações locais em config/CRDs/TLS)

Pré-requisito de `0038` (`#14532`) e irmão de `0035` (`#14504`).

## O que mudou no oficial
Permite configurar opções TLS (`minVersion`, `maxVersion`, `cipherSuites`, `curvePreferences`, etc., ou referência a TLS options) em `ServersTransport` HTTP (estático e dinâmico, incluindo CRD `ServersTransport`), permitindo controlar negociação TLS/pós-quântica com backends (`pkg/config/dynamic/http_config.go`, `pkg/config/static/static_config.go`, `pkg/server/service/transport.go`, `pkg/tls/tlsmanager.go`, `pkg/provider/kubernetes/crd/traefikio/v1alpha1/serverstransport.go`, CRDs YAML e docs).

## Impacto no Traefix
- **Não** fazer cherry-pick direto de `703146d16`: ele é do branch `v2.11` (contém CRDs `traefik.containo.us_*` e `docs/content/migration/v2.md`).
- A versão v3 real (31 arquivos, +357/-50) está no diff do merge `f7f13ffce^1..f7f13ffce` (excluindo Dockerfile/README/go.mod que vieram de outros PRs do mesmo merge).
- `pkg/config/dynamic/http_config.go`, `pkg/config/static/static_config.go` e os CRDs gerados (`kubernetes-crd-definition-v1.yml`, `traefik.io_serverstransports.yaml`) têm campos exclusivos do Traefix (ex.: `#13084` `DisableCompression`, malha, middlewares locais). Todos os arquivos gerados devem ser regenerados via `make generate` e `make generate-crd`.

## Plano de implementação
1. Extrair a mudança v3 do código-fonte (sem arquivos gerados) de `git diff f7f13ffce^1 f7f13ffce -- pkg/config/ pkg/provider/ pkg/server/service/ pkg/tls/ docs/content/reference/routing-configuration/ docs/content/security/ docs/content/migrate/v3.md`.
2. Aplicar manualmente em `pkg/config/dynamic/http_config.go`, `pkg/config/static/static_config.go`, `pkg/provider/kubernetes/crd/traefikio/v1alpha1/serverstransport.go`, `pkg/provider/kubernetes/crd/kubernetes.go`, `pkg/provider/traefik/internal.go`, `pkg/server/service/transport.go`, `pkg/tls/tlsmanager.go` e seus testes, preservando todos os campos locais do Traefix.
3. Rodar `make generate` e `make generate-crd` para regenerar `zz_generated.deepcopy.go` e os manifestos YAML de CRD mantendo os campos do Traefix intactos.
4. Testes: `go test ./pkg/tls/... ./pkg/server/service/... ./pkg/provider/kubernetes/crd/... ./pkg/provider/traefik/...` e `make validate`.

## Critério de pronto
- `ServersTransport` HTTP suporta opções TLS no Traefix com CRDs e deepcopies regenerados sem perder campos locais.
- `go test` nos pacotes afetados e `make validate` passam.
