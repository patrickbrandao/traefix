# 0054 — Fix misleading PathPrefix error in PathRegexp

- **Status:** aplicada `b83260119`
- **Tipo:** bugfix
- **Prioridade:** baixa
- **Upstream:** traefik/traefik#14598 — commits `4cd7f057c` (branch v3.8)
- **Aplica limpo:** sim
- **Conflito com Traefix:** não

## O que mudou no oficial
Corrige a mensagem de erro no matcher `PathRegexp` em `pkg/muxer/http/matcher.go`, que mencionava incorretamente `PathPrefix` quando a expressão não começava com `/`.

## Impacto no Traefix
- `pkg/muxer/http/matcher.go` tem o import local `#14154` (`4771b0bb7`, trailing dot em `HostRegexp`), mas o commit aplica **limpo** e não toca nessa função.

## Plano de implementação
1. `git cherry-pick -x 4cd7f057c`
2. Testes: `go test ./pkg/muxer/http/...` e `make lint`.

## Critério de pronto
- Mensagem de erro de `PathRegexp` corrigida.
- `go test ./pkg/muxer/http/...` e `make lint` passam.
