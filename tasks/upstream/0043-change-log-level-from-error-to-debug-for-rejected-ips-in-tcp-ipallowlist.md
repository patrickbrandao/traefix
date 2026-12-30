# 0043 — Change log level from ERROR to DEBUG for rejected IPs in TCP IPAllowList

- **Status:** aplicada `9516270e7`
- **Tipo:** bugfix
- **Prioridade:** baixa
- **Upstream:** traefik/traefik#13586 — commits `e540e90b4` (branch v3.8)
- **Aplica limpo:** não (arquivos em conflito: `docs/content/migrate/v3.md`)
- **Conflito com Traefix:** não (todos os arquivos Go aplicam limpo)

Corresponde à task pendente `tasks/upstream-prs/13586-change-log-level-from-error-to-debug-for-rejected-ips-in-tcp.md`.

## O que mudou no oficial
Rebaixa o log de IP rejeitado nos middlewares TCP `IPAllowList` e `IPWhiteList` de `ERROR` para `DEBUG` (`pkg/middlewares/tcp/ipallowlist/ip_allowlist.go`, `ip_allowlist_test.go`, `pkg/middlewares/tcp/ipwhitelist/ip_whitelist.go`), alinhando com o comportamento do middleware HTTP e reduzindo ruído em produção.

## Impacto no Traefix
- Nenhuma alteração local nos pacotes `pkg/middlewares/tcp/ipallowlist/` e `ipwhitelist/`; apenas `docs/content/migrate/v3.md` entra em conflito.

## Plano de implementação
1. `git cherry-pick -x e540e90b4` e resolver o conflito em `docs/content/migrate/v3.md`.
2. Testes: `go test ./pkg/middlewares/tcp/ipallowlist/... ./pkg/middlewares/tcp/ipwhitelist/...` e `make lint`.
3. Marcar `tasks/upstream-prs/13586-change-log-level-from-error-to-debug-for-rejected-ips-in-tcp.md` como absorvida.

## Critério de pronto
- Rejeições do TCP IPAllowList/IPWhiteList logadas em `DEBUG`.
- Testes dos pacotes TCP allowlist/whitelist e `make lint` passam.
