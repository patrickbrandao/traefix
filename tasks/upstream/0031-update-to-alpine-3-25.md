# 0031 — Update to Alpine 3.25

- **Status:** aplicada `edfdaa575`
- **Tipo:** deps
- **Prioridade:** baixa
- **Upstream:** traefik/traefik#14452 — commits `80d39e414` (branch v2.11)
- **Aplica limpo:** não (arquivos em conflito: `webui/Dockerfile` — no v3 é `webui/buildx.Dockerfile`)
- **Conflito com Traefix:** não (mas exige cuidado com `Dockerfile.traefix`, que é arquivo exclusivo do Traefix)

## O que mudou no oficial
Atualiza a imagem base de `alpine:3.24` para `alpine:3.25` em `Dockerfile`, `docs/check.Dockerfile`, `docs/docs.Dockerfile` e `webui/buildx.Dockerfile` (no merge v3 `f7f13ffce`).

## Impacto no Traefix
- `Dockerfile.traefix` é exclusivo do Traefix (nunca deve ser sobrescrito pelo upstream) e atualmente usa `FROM alpine:3.24` na linha 50.
- Vale atualizar os Dockerfiles oficiais para manter paridade e **avaliar** atualizar `Dockerfile.traefix` (e `Dockerfile.traefix-infopage`, se existir) para `alpine:3.25` em passo separado e testado.

## Plano de implementação
1. Aplicar o bump `alpine:3.24` → `alpine:3.25` em `Dockerfile`, `docs/check.Dockerfile`, `docs/docs.Dockerfile` e `webui/buildx.Dockerfile` (conforme `git diff f7f13ffce^1 f7f13ffce -- Dockerfile docs/ webui/`).
2. Avaliar atualizar também a linha 50 de `Dockerfile.traefix` para `FROM alpine:3.25` e testar o build da imagem com `scripts/traefix/docker-build.sh`.

## Critério de pronto
- Dockerfiles do repositório atualizados para `alpine:3.25` sem sobrescrever customizações do `Dockerfile.traefix`.
- Build da imagem Docker do Traefix validado.
