# 0037 — Bump github.com/go-acme/lego/v5 to v5.10.3 (e golang.org/x/net v0.65.0)

- **Status:** aplicada `bc1a8993c`
- **Tipo:** deps
- **Prioridade:** média
- **Upstream:** traefik/traefik#14343, #14413, #14467, #14510, #14519, #14537, #14549 — commits `f74390a2b` (v5.7.0), `6ef80085a` (v5.8.2), `a4800be41` (v5.9.0), `b819cbd56` (v5.10.0), `d3c2b0346` (v5.10.1), `39906b52e` (v5.10.3, v3.7), `72102b2ce` (v5.10.3, v2.11)
- **Aplica limpo:** não (arquivos em conflito: `go.mod`, `go.sum`)
- **Conflito com Traefix:** sim (fork)

Pré-requisito de `0041` (suporte a ML-DSA em ACME resolvers).

## O que mudou no oficial
Série de 7 bumps que leva `github.com/go-acme/lego/v5` de `v5.6.0` até `v5.10.3`, trazendo junto atualizações de dependências diretas e indiretas:
- `golang.org/x/net`: **`v0.62.0` → `v0.63.0`** (em `#14343`) → **`v0.65.0`** (em `#14537`).
- `golang.org/x/crypto` `v0.59.0` → `v0.61.0`, `golang.org/x/mod` `v0.42.0` → `v0.43.0`, `golang.org/x/sys` `v0.50.0` → `v0.51.0`, `golang.org/x/text` `v0.44.0` → `v0.45.0`, `golang.org/x/tools` `v0.52.0` → `v0.53.0`.
- `github.com/miekg/dns` `v1.1.73` → `v1.1.74`, `google.golang.org/grpc` `v1.84.0` → `v1.85.0`, `github.com/aws/aws-sdk-go-v2` `v1.47.5` → `v1.48.0`, `go-jose/v4` `v4.1.6` → `v4.1.9`, SDKs DNS do lego (incluindo suporte a ML-DSA no `certcrypto` a partir de v5.10).

## Impacto no Traefix
- **Dependência com fork:** o Traefix mantém `replace golang.org/x/net => github.com/patrickbrandao/traefix-net v0.62.0-traefix.1` no `go.mod` (usado pelo fingerprint HTTP/2).
- Atualizar `lego/v5` para `v5.10.3` sobe o `require` de `golang.org/x/net` para `v0.65.0`; aplicá-lo sozinho deixaria o `replace` anulando o bump e quebraria `scripts/traefix/check-forks.sh`.
- O cluster ACME do Traefix (`pkg/provider/acme/` + `certStore` Valkey/Redis) usa `lego/v5` — após atualizar, rodar os testes de ACME e `pkg/cluster/` para confirmar compatibilidade da API do `lego/v5.10.3`.

## Plano de implementação
1. Acionar o agente `.claude/agents/traefix-net.md` para rebasear `github.com/patrickbrandao/traefix-net` sobre `v0.65.0`, validar os ganchos de fingerprint HTTP/2 e publicar a tag `v0.65.0-traefix.1` (ou equivalente).
2. Atualizar **juntos** no `go.mod` do Traefix:
   - `go get github.com/go-acme/lego/v5@v5.10.3 golang.org/x/net@v0.65.0`
   - atualizar `replace golang.org/x/net => github.com/patrickbrandao/traefix-net v0.65.0-traefix.1`
   - rodar `go mod tidy`
3. Validar com `scripts/traefix/check-forks.sh`.
4. Testes: `go test ./pkg/provider/acme/... ./pkg/cluster/... ./pkg/fingerprint/...` e `go build ./...`.

## Critério de pronto
- Fork `traefix-net` rebaseado em `v0.65.0` com fingerprint HTTP/2 preservado.
- `lego/v5` em `v5.10.3`, `require` e `replace` de `golang.org/x/net` alinhados em `v0.65.0`.
- `scripts/traefix/check-forks.sh`, testes de ACME/cluster/fingerprint e `go build ./...` passam.
