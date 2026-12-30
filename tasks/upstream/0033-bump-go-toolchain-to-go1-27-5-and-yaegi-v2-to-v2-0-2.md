# 0033 — Bump Go toolchain to go1.27.5 and yaegi/v2 to v2.0.2

- **Status:** aplicada `05682ec8a`
- **Tipo:** deps
- **Prioridade:** média
- **Upstream:** traefik/traefik#14371, traefik/traefik#14495, traefik/traefik#14496 — commits `63ee61c91` (branch v2.11), `676fa0fdd` (branch v2.11), `ca18c3191` (branch v3.8)
- **Aplica limpo:** não (arquivos em conflito em `ca18c3191`: `go.mod`, `go.sum`)
- **Conflito com Traefix:** não (mas atenção aos workflows/Dockerfiles exclusivos do Traefix)

## O que mudou no oficial
- `#14371` (`63ee61c91`): passa a fixar a diretiva `toolchain` no `go.mod` no último patch release do Go (`toolchain go1.27.4`), com helper `script/check-go-toolchain.sh` e targets `check-go-toolchain`/`update-go-toolchain` no `Makefile`.
- `#14495` (`676fa0fdd`, v2.11) e `#14496` (`ca18c3191`, v3.8): atualizam `toolchain` para `go1.27.5` e sobem `github.com/traefik/yaegi/v2` de `v2.0.0` para `v2.0.2` (cujos símbolos AOT foram regenerados para `go1.27.5`).

## Impacto no Traefix
- `go.mod` / `go.sum` têm dependências locais do Traefix e o bloco `replace` dos forks `traefix-*`.
- O bump **não toca** `quic-go`, `qpack` nem `golang.org/x/net`.
- Conferir se `Dockerfile.traefix`, `.github/workflows/traefix-*.yaml` e `scripts/traefix/release-binaries.sh` fixam `GO_VERSION` (se sim, alinhar com `1.27.5` ou compatível com `toolchain go1.27.5`).
- O `go.mod` do Traefix ainda não tinha a linha `toolchain` (por isso o conflito em `ca18c3191`).

## Plano de implementação
1. Adicionar `toolchain go1.27.5` ao `go.mod` logo após `go 1.27.0` e atualizar `github.com/traefik/yaegi/v2` para `v2.0.2` (`go get github.com/traefik/yaegi/v2@v2.0.2 && go mod tidy`).
2. Opcionalmente incorporar `script/check-go-toolchain.sh` e os targets do `Makefile` de `63ee61c91` (sem tocar em `.github/workflows/traefix-*`).
3. Conferir `GO_VERSION` em `Dockerfile.traefix` e `.github/workflows/traefix-*.yaml`.
4. Validar com `scripts/traefix/check-forks.sh`, `go test ./pkg/plugins/...` e `go build ./...`.

## Critério de pronto
- `toolchain go1.27.5` e `github.com/traefik/yaegi/v2 v2.0.2` no `go.mod`; bloco `replace` dos forks intacto.
- `scripts/traefix/check-forks.sh`, `go test ./pkg/plugins/...` e `go build ./...` passam.
