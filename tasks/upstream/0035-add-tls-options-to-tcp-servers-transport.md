# 0035 — Add TLS options to TCP servers transport

- **Status:** aplicada `bed473daa`
- **Tipo:** feature
- **Prioridade:** média
- **Upstream:** traefik/traefik#14504 — commits `e0e39237d` (branch v3.7)
- **Aplica limpo:** não (arquivos em conflito: 16 arquivos, incluindo CRDs gerados, `pkg/config/dynamic/tcp_config.go`, `pkg/server/service/tcp/service.go`, `pkg/tls/tlsmanager.go`, `cmd/traefik/traefik.go` e docs)
- **Conflito com Traefix:** não (conflitos textuais com alterações locais em config TCP, malha e CRDs)

Relacionada a `0034` (`#14468`) e pré-requisito de `0038` (`#14532`).

## O que mudou no oficial
Estende o suporte a opções TLS de `#14468` para `ServersTransportTCP` (configuração estática, dinâmica e CRD `ServersTransportTCP`), atualizando `pkg/config/dynamic/tcp_config.go`, `pkg/provider/kubernetes/crd/traefikio/v1alpha1/serverstransporttcp.go`, `pkg/server/service/tcp/`, `pkg/tls/`, `cmd/traefik/traefik.go`, CRDs e docs (33 arquivos).

## Impacto no Traefix
- 20 dos 33 arquivos têm alterações locais (CRDs com campos do Traefix, `cmd/traefik/traefik.go` com malha/cluster/prefixos de labels, `pkg/config/dynamic/tcp_config.go` com campos da malha TCP).
- Aplicar após `0034` (`#14468`) reduz significativamente os conflitos em `pkg/tls/` e CRDs.
- Regenerar CRDs e deepcopy com `make generate` e `make generate-crd` preservando todas as extensões do Traefix.

## Plano de implementação
1. Aplicar `0034` (`#14468`) antes desta task.
2. `git cherry-pick -x e0e39237d` e resolver conflitos em `pkg/config/`, `pkg/server/service/tcp/`, `pkg/tls/`, `cmd/traefik/traefik.go` e docs preservando as alterações da malha TCP e demais recursos do Traefix.
3. Rodar `make generate` e `make generate-crd`.
4. Testes: `go test ./pkg/tls/... ./pkg/server/service/tcp/... ./pkg/provider/kubernetes/crd/...` e `make validate`.

## Critério de pronto
- `ServersTransportTCP` suporta opções TLS; CRDs e deepcopies regenerados com zero perda de campos locais.
- Testes unitários e `make validate` passam.
