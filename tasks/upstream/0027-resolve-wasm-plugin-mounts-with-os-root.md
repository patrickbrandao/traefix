# 0027 — Resolve WASM plugin mounts with os.Root

- **Status:** aplicada `0b93255b9`
- **Tipo:** segurança
- **Prioridade:** alta
- **Upstream:** traefik/traefik#14435 — commits `91bc124cb` (branch v3.7)
- **Aplica limpo:** não (arquivos em conflito: `docs/content/migrate/v3.md`, `docs/content/reference/install-configuration/experimental/plugins.md`)
- **Conflito com Traefix:** não (todos os arquivos Go de `pkg/plugins/` aplicam limpo!)

## O que mudou no oficial
Resolve os caminhos de mounts de plugins WASM usando `os.Root` tanto no runtime `wazero` quanto na extensão `wasi-go` (sockets), impedindo que um plugin WASM escape dos diretórios montados seguindo ou criando symlinks (`pkg/plugins/middlewarewasm.go`, `wasip.go`, `wasip_mounts.go`, `wasip_mounts_test.go`, `wasip_test.go`, `middlewarewasm_test.go`). Atualiza `migrate/v3.md` e `experimental/plugins.md`.

## Impacto no Traefix
- Todos os arquivos de código em `pkg/plugins/` aplicam **limpo**, sem conflito com as alterações locais do Traefix (cache de plugins `#13006`, logger `#14134`, middleware nativo Coraza).
- Os únicos conflitos são em 2 arquivos de documentação (`migrate/v3.md` e `experimental/plugins.md`).
- Alta relevância de segurança para isolamento de plugins WASM.

## Plano de implementação
1. `git cherry-pick -x 91bc124cb` e resolver apenas os conflitos de documentação em `docs/content/migrate/v3.md` e `docs/content/reference/install-configuration/experimental/plugins.md`.
2. Testes: `go test -race ./pkg/plugins/...` e `make lint`.

## Critério de pronto
- Mounts de plugins WASM confinados com `os.Root` (sem escape por symlink).
- `go test -race ./pkg/plugins/...` e `make lint` passam.
