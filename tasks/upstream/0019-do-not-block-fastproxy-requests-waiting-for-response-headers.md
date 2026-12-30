# 0019 — Do not block FastProxy requests waiting for the response headers

- **Status:** aplicada `8219fc5b6`
- **Tipo:** bugfix
- **Prioridade:** média
- **Upstream:** traefik/traefik#14308 — commits `cf6bc16ef` (branch v3.8)
- **Aplica limpo:** não (arquivos em conflito: `pkg/proxy/fast/connpool.go`, `pkg/proxy/fast/proxy.go`, `pkg/proxy/fast/proxy_test.go`)
- **Conflito com Traefix:** não

## O que mudou no oficial
Corrige o FastProxy (`pkg/proxy/fast/proxy.go`, `connpool.go`, `proxy_test.go`) para não bloquear o envio do corpo da requisição ou a liberação da conexão enquanto aguarda headers de resposta (cenários de streaming/full-duplex/cancelamento de contexto).

## Impacto no Traefix
- Os 3 arquivos foram alterados localmente por imports anteriores de PRs do próprio upstream (`#13760` fechamento do pool, `#13747` timeouts de leitura/escrita em `ServersTransport`, `#13569` abortar resposta após início).
- Nenhuma funcionalidade exclusiva do Traefix altera o `pkg/proxy/fast/`; o conflito é apenas com esses imports já presentes, devendo preservar todos os fixes locais já importados (`#13760`, `#13747`, `#13569`).

## Plano de implementação
1. `git cherry-pick -x cf6bc16ef` e resolver conflitos em `pkg/proxy/fast/connpool.go`, `proxy.go` e `proxy_test.go` mantendo intactos os comportamentos dos imports `#13760`, `#13747` e `#13569`.
2. Testes: `go test -race ./pkg/proxy/fast/...` e `make lint`.

## Critério de pronto
- FastProxy não bloqueia aguardando headers de resposta; todos os fixes locais anteriores em `pkg/proxy/fast/` preservados.
- `go test -race ./pkg/proxy/fast/...` passa sem erros ou data races.
