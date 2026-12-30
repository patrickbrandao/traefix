# 0046 — Bump github.com/docker/cli to v29.10.2

- **Status:** aplicada `de3cd6ded`
- **Tipo:** deps
- **Prioridade:** baixa
- **Upstream:** traefik/traefik#14514 — commits `f1aeb5719` (branch v2.11)
- **Aplica limpo:** não (arquivos em conflito: `go.mod`, `go.sum`)
- **Conflito com Traefix:** não

## O que mudou no oficial
Atualiza no `go.mod` / `go.sum`:
- `github.com/docker/cli` `v29.8.1+incompatible` → `v29.10.2+incompatible`
- `github.com/docker/go-connections` `v0.8.1` → `v0.8.2`
- `github.com/moby/moby/api` `v1.56.0` → `v1.57.1`
- `github.com/moby/moby/client` `v0.6.0` → `v0.6.4`
- `github.com/Azure/go-ansiterm` (indireta)

## Impacto no Traefix
- **Não toca** `quic-go`, `qpack` nem `golang.org/x/net`.
- O Traefix tem suporte a prefixos configuráveis de labels (`traefix.*` / `traefik.*`, commit `eaf6d06db`) e `ExposedPorts` (`#13404`) no provider Docker — testar `pkg/provider/docker/...` após o bump.

## Plano de implementação
1. Atualizar no `go.mod`: `go get github.com/docker/cli@v29.10.2+incompatible github.com/docker/go-connections@v0.8.2 github.com/moby/moby/api@v1.57.1 github.com/moby/moby/client@v0.6.4 && go mod tidy`.
2. Validar com `scripts/traefix/check-forks.sh`.
3. Testes: `go test ./pkg/provider/docker/...` e `go build ./...`.

## Critério de pronto
- Dependências Docker/Moby atualizadas; bloco `replace` dos forks intacto.
- `scripts/traefix/check-forks.sh` e `go test ./pkg/provider/docker/...` passam.
