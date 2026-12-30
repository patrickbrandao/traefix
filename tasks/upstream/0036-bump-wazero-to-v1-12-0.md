# 0036 — Bump github.com/tetratelabs/wazero to v1.12.0

- **Status:** aplicada `8b22130c6`
- **Tipo:** bugfix
- **Prioridade:** média
- **Upstream:** traefik/traefik#14502 — commits `af3756b06` (branch v3.8)
- **Aplica limpo:** não (arquivos em conflito: `go.mod`, `go.sum`)
- **Conflito com Traefix:** não

## O que mudou no oficial
`go.mod` / `go.sum`: atualiza `github.com/tetratelabs/wazero` de `v1.8.0` para `v1.12.0`, corrigindo crash fatal (`runtime: split stack overflow`) de plugins WASM locais na primeira requisição em CPUs amd64 recentes (issue `#14499`).

## Impacto no Traefix
- O conflito em `go.mod` / `go.sum` é apenas de contexto devido às dependências locais do Traefix.
- O bump **não toca** `quic-go`, `qpack` nem `golang.org/x/net`.
- Relevante para o Traefix porque o projeto suporta plugins WASM (e também inclui o fix de segurança de mounts WASM da task `0027`).

## Plano de implementação
1. Rodar `go get github.com/tetratelabs/wazero@v1.12.0 && go mod tidy`.
2. Validar com `scripts/traefix/check-forks.sh`.
3. Testes: `go test ./pkg/plugins/...` e `go build ./...`.

## Critério de pronto
- `github.com/tetratelabs/wazero` em `v1.12.0` no `go.mod`; bloco `replace` dos forks intacto.
- `scripts/traefix/check-forks.sh`, `go test ./pkg/plugins/...` e `go build ./...` passam.
