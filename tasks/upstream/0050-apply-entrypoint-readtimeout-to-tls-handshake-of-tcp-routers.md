# 0050 — Apply the entryPoint readTimeout to the TLS handshake of TCP routers

- **Status:** aplicada `2167e868b`
- **Tipo:** segurança
- **Prioridade:** alta
- **Upstream:** traefik/traefik#14431 — commits `2472a325a` (branch v2.11); versão v3 resolvida no merge `9695ba400`
- **Aplica limpo:** não (arquivos em conflito: `docs/content/routing/entrypoints.md`, `pkg/server/router/tcp/manager.go`, `pkg/server/router/tcp/manager_test.go`, `pkg/server/routerfactory.go`)
- **Conflito com Traefix:** não (conflitos são por base v2.11 com imports `traefik/v2` + alterações da malha TCP do Traefix em `manager.go` e `routerfactory.go`)

## O que mudou no oficial
Aplica o `readTimeout` do `entryPoint` ao handshake TLS de routers TCP com terminação TLS (antes apenas routers HTTPS tinham o handshake TLS limitado por `readTimeout`, deixando routers TCP vulneráveis a conexões lentas/penduradas tipo slowloris).
- Versão v3 (merge `9695ba400`, 7 arquivos, +330/-14): `pkg/tcp/tls.go`, `pkg/tcp/tls_test.go`, `pkg/server/routerfactory.go`, `pkg/server/router/tcp/manager.go`, `manager_test.go`, `router_test.go` e `docs/content/reference/install-configuration/entrypoints.md`.

## Impacto no Traefix
- **Não** fazer cherry-pick direto de `2472a325a`: veio do branch `v2.11` e traz imports `github.com/traefik/traefik/v2/...` e doc v2 (`docs/content/routing/entrypoints.md`).
- `pkg/server/router/tcp/manager.go` e `pkg/server/routerfactory.go` foram alterados localmente pelo Traefix para o roteamento TCP/UDP na malha (`e676035b6`, `bed4ffe2a`) e para o fingerprint no entrypoint.
- **Prioridade do Traefix:** ao propagar `readTimeouts` para `tcprouter.NewManager` e para `pkg/tcp/tls.go`, preservar a assinatura/integração com a malha TCP e verificar que a deadline aplicada ao handshake TLS é limpa (`SetDeadline(time.Time{})`) após o handshake (como o oficial faz) para não derrubar conexões TCP de longa duração ou túneis da malha.

## Plano de implementação
1. Extrair o diff da versão v3 com `git diff 9695ba400^1 9695ba400` (apenas arquivos de `pkg/tcp/`, `pkg/server/` e `docs/content/reference/install-configuration/entrypoints.md`).
2. Aplicar `pkg/tcp/tls.go` e `pkg/tcp/tls_test.go` (sem imports `v2`).
3. Integrar `readTimeouts` em `pkg/server/routerfactory.go` e `pkg/server/router/tcp/manager.go` preservando integralmente o encaminhamento TCP/UDP da malha (`e676035b6`, `bed4ffe2a`).
4. Conferir que nenhum import `github.com/traefik/traefik/v2` foi introduzido.
5. Testes: `go test -race ./pkg/tcp/... ./pkg/server/router/tcp/... ./pkg/server/... ./pkg/mesh/...` e `make lint`.

## Critério de pronto
- Handshake TLS de routers TCP respeita `entryPoint.transport.respondingTimeouts.readTimeout` e limpa o deadline após o handshake.
- Malha TCP/UDP e fingerprint intactos; zero imports `traefik/v2`; testes e `make lint` passam.
