# 0026 — Bump go.etcd.io/etcd modules to v3.7.4

- **Status:** aplicada `7df990e4f`
- **Tipo:** deps
- **Prioridade:** baixa
- **Upstream:** traefik/traefik#14429 — commits `9d2176161` (branch v3.8)
- **Aplica limpo:** sim
- **Conflito com Traefix:** não

## O que mudou no oficial
`go.mod` / `go.sum`: atualiza `go.etcd.io/etcd/api/v3`, `client/pkg/v3` e `client/v3` (dependências indiretas trazidas pelo Gateway API) de `v3.7.0` para `v3.7.4`.

## Impacto no Traefix
- O Traefix tem alterações locais no `go.mod` (Coraza, miniredis, bloco `replace` dos forks), mas este bump aplica limpo e **não toca** `quic-go`, `qpack` nem `golang.org/x/net`.

## Plano de implementação
1. `git cherry-pick -x 9d2176161`
2. Validar com `scripts/traefix/check-forks.sh` e `go mod tidy -diff`.
3. Testes: `go build ./...` e `go test ./pkg/provider/kv/etcd/...`.

## Critério de pronto
- Módulos `go.etcd.io/etcd/*` em `v3.7.4`; bloco `replace` dos forks intacto.
- `scripts/traefix/check-forks.sh` e `go build ./...` passam.
