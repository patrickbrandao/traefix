# 0049 — Derive the ingress-nginx auth identity headers from the request

- **Status:** aplicada `61de0ca13`
- **Tipo:** segurança
- **Prioridade:** média
- **Upstream:** traefik/traefik#14367 — commits `ab8bce336` (branch v3.7)
- **Aplica limpo:** não (arquivos em conflito: `docs/content/migrate/v3.md`, `docs/content/reference/routing-configuration/kubernetes/ingress-nginx.md`, `pkg/middlewares/ingressnginx/interpolation.go`, `pkg/middlewares/ingressnginx/interpolation_test.go`, `pkg/middlewares/ingressnginx/rewritetarget/rewrite_target_test.go`, `pkg/middlewares/ingressnginx/snippet/snippet.go`)
- **Conflito com Traefix:** não (conflitos textuais com imports locais no provider/middlewares ingress-nginx e customerrors)

## O que mudou no oficial
No subrequest de `auth-url` do provider `ingress-nginx`, passa a derivar os headers de identidade `X-Original-URL`, `X-Original-Method`, `X-Original-URI`, `X-Auth-Request-Redirect`, `X-Real-IP` e `X-Scheme` diretamente da requisição recebida (em vez de confiar/repassar valores enviados pelo cliente), remove `X-Sent-From`, mantendo sobrescrita explícita por `proxy_set_header` em `auth-snippet`. Toca 12 arquivos em `pkg/middlewares/ingressnginx/`, `pkg/middlewares/customerrors/`, `pkg/provider/kubernetes/ingress-nginx/` e docs.

## Impacto no Traefix
- 10 dos 12 arquivos têm alterações locais (task `0002`, task `0011`, import `#12858` em `custom_errors.go`).
- Sem conflito conceitual com recursos exclusivos do Traefix; melhora a segurança de autenticação externa (ex.: Authelia) evitando spoofing de `X-Original-URI`/`X-Scheme`.
- Preservar o comportamento local do import `#12858` em `pkg/middlewares/customerrors/custom_errors.go` e do modificador `^~` (task `0011`) em `ingress-nginx`.

## Plano de implementação
1. `git cherry-pick -x ab8bce336` e resolver os 6 conflitos em `pkg/middlewares/ingressnginx/*` e docs preservando as mudanças locais das tasks `0002`, `0011` e `#12858`.
2. Testes: `go test ./pkg/middlewares/ingressnginx/... ./pkg/middlewares/customerrors/... ./pkg/provider/kubernetes/ingress-nginx/...` e `make lint`.

## Critério de pronto
- Headers de identidade do `auth-url` derivados da requisição real; `X-Sent-From` removido; `auth-snippet` `proxy_set_header` continua sobrescrevendo.
- Testes unitários de `ingressnginx`, `customerrors` e `provider/kubernetes/ingress-nginx` + `make lint` passam.
