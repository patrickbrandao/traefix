# 0016 — Bump github.com/quic-go/quic-go to v0.66.0

- **Status:** aplicada `446c67848`
- **Tipo:** deps
- **Prioridade:** média
- **Upstream:** traefik/traefik#14373 — commits `a419946f6` (branch v3.8)
- **Aplica limpo:** não (arquivos em conflito: `go.sum`)
- **Conflito com Traefix:** sim (fork)

## O que mudou no oficial
`go.mod` / `go.sum`: atualiza `github.com/quic-go/quic-go` de `v0.65.0` para `v0.66.0`.

## Impacto no Traefix
- **Dependência com fork:** o Traefix mantém `replace github.com/quic-go/quic-go => github.com/patrickbrandao/traefix-quic-go v0.65.0-traefix.3` no fim do `go.mod` (usado pela captura de fingerprint QUIC/HTTP3).
- Aplicar o PR oficial sozinho **não pode** ser feito: o `replace` anularia o bump e `scripts/traefix/check-forks.sh` falharia por divergência entre a versão em `require` (`v0.66.0`) e a tag do fork (`v0.65.0-traefix.3`).
- `github.com/quic-go/qpack` permanece em `v0.6.0` (sem alteração no upstream).

## Plano de implementação
1. Acionar o agente `.claude/agents/traefix-quic-go.md` para rebasear `github.com/patrickbrandao/traefix-quic-go` sobre `v0.66.0`, validar os ganchos de fingerprint QUIC/TLS, publicar a nova tag `v0.66.0-traefix.1` (ou equivalente).
2. Atualizar **juntos** no `go.mod` do Traefix:
   - `require`: `github.com/quic-go/quic-go v0.66.0`
   - `replace`: `github.com/quic-go/quic-go => github.com/patrickbrandao/traefix-quic-go v0.66.0-traefix.1`
3. Rodar `go mod tidy` e validar com `scripts/traefix/check-forks.sh`.
4. Testes: `go test ./pkg/server/... ./pkg/fingerprint/...` e `go build ./...`.

## Critério de pronto
- Fork `traefix-quic-go` rebaseado em `v0.66.0` com todos os ganchos de fingerprint preservados e testados.
- `require` e `replace` de `quic-go` alinhados em `v0.66.0`; `scripts/traefix/check-forks.sh` e `go build ./...` sem erros.
