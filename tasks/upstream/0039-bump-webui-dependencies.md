# 0039 — Bump webui dependencies

- **Status:** aplicada `11f6db382`
- **Tipo:** deps
- **Prioridade:** baixa
- **Upstream:** traefik/traefik#14518 — commits `6ac5025a3` (branch v3.7)
- **Aplica limpo:** sim
- **Conflito com Traefix:** não

## O que mudou no oficial
Atualiza dependências diretas e indiretas do dashboard React em `webui/package.json` e `webui/yarn.lock`.

## Impacto no Traefix
- Nenhuma alteração local nos arquivos `webui/package.json` e `webui/yarn.lock`; aplica limpo.
- Como os assets embutidos em `webui/static/` são embarcados no binário Go (`webui/embed.go`), após o bump é recomendável regenerar com `make generate-webui` (requer Docker) caso o build altere os assets.

## Plano de implementação
1. `git cherry-pick -x 6ac5025a3`
2. Rodar `make generate-webui` (ou validar build do stage `webui` via `Dockerfile.traefix`).
3. Conferir que o dashboard carrega sem erros no build.

## Critério de pronto
- `webui/package.json` e `webui/yarn.lock` atualizados; build da WebUI sem falhas.
