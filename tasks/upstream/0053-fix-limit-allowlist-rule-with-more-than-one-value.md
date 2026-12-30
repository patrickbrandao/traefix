# 0053 — Fix limit-allowlist rule with more than one value

- **Status:** aplicada `0c646a7cd`
- **Tipo:** bugfix
- **Prioridade:** baixa
- **Upstream:** traefik/traefik#14489 — commits `2a00766ee` (branch v3.8)
- **Aplica limpo:** sim
- **Conflito com Traefix:** não

## O que mudou no oficial
Corrige a geração da regra de `nginx.ingress.kubernetes.io/limit-allowlist` no tradutor `ingress-nginx` quando há mais de um CIDR/IP na lista (`pkg/provider/kubernetes/ingress-nginx/translator.go`, `translator_test.go`, `kubernetes_test.go`).

## Impacto no Traefix
- Apesar de os 3 arquivos terem sido tocados pelas tasks `0002`, `0010` e `0011`, o commit aplica **limpo**, sem conflito com alterações locais.

## Plano de implementação
1. `git cherry-pick -x 2a00766ee`
2. Testes: `go test ./pkg/provider/kubernetes/ingress-nginx/...` e `make lint`.

## Critério de pronto
- Regra `limit-allowlist` com múltiplos valores gerada corretamente.
- `go test ./pkg/provider/kubernetes/ingress-nginx/...` e `make lint` passam.
