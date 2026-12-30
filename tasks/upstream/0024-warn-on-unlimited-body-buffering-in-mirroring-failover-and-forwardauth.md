# 0024 — Warn on unlimited body buffering in mirroring, failover and forwardAuth

- **Status:** aplicada `b622a8647`
- **Tipo:** segurança
- **Prioridade:** média
- **Upstream:** traefik/traefik#14416, traefik/traefik#14415 — commits `3a460a7e6` (branch v2.11), `2bcec35d9` (branch v3.7)
- **Aplica limpo:** não (arquivos em conflito em `2bcec35d9`: `docs/content/reference/routing-configuration/http/load-balancing/service.md`, `pkg/config/dynamic/middlewares.go`, `pkg/provider/kubernetes/crd/kubernetes_test.go`, `pkg/server/service/loadbalancer/mirror/mirror.go`, `pkg/server/service/loadbalancer/mirror/mirror_test.go`, `pkg/server/service/service.go`)
- **Conflito com Traefix:** não (atenção redobrada em `pkg/middlewares/auth/forward.go` e `pkg/config/dynamic/middlewares.go` por causa das extensões locais do Traefix)

## O que mudou no oficial
- `#14415` (versão v3, que engloba e amplia `#14416` do v2.11):
  - **Mirroring:** loga aviso quando `mirrorBody: true` e `maxBodySize < 0` (ilimitado por padrão, `-1`).
  - **Failover:** loga aviso quando `errors.status` está definido e `errors.maxRequestBodyBytes < 0`.
  - **ForwardAuth:** corrige o aviso de `maxBodySize` com `forwardBody: true` (antes checava `config.MaxBodySize == nil`, mas `SetDefaults` define `-1`, impedindo o log na maioria dos providers); passa a checar `fa.forwardBody && fa.maxBodySize < 0` e adiciona `maxResponseBodySize` default.
  - Atualiza docs de `service.md`, `forwardauth.md` e `traefikservice.md`.

## Impacto no Traefix
- `pkg/middlewares/auth/forward.go` e `pkg/config/dynamic/middlewares.go` têm alterações substanciais do Traefix (`failOpen`, `requestHeaders`, timeout configurável `#14024`, `service` `#13832`, fix `d1939d44b` contra bypass de negação em erro de leitura de corpo).
- `pkg/server/service/loadbalancer/mirror/` e `pkg/server/service/service.go` foram alterados localmente por `ce0d691eb` (hardening de mirror aborts) e `#14299`.
- **Prioridade do Traefix:** preservar rigorosamente toda a lógica de `failOpen`, `requestHeaders`, timeout e hardening de mirror; incorporar apenas as verificações de aviso de buffer ilimitado e o default de `maxResponseBodySize` (se ainda ausente).

## Plano de implementação
1. Ignorar `3a460a7e6` (branch v2.11, já superado por `2bcec35d9` em v3).
2. `git cherry-pick -x 2bcec35d9` e resolver conflitos nos 6 arquivos mantendo intactas as extensões locais em `pkg/middlewares/auth/forward.go`, `pkg/config/dynamic/middlewares.go`, `mirror.go` e `service.go`.
3. Verificar em `forwardauth.md` que a documentação local de `failOpen` e `requestHeaders` não seja perdida.
4. Testes: `go test -race ./pkg/middlewares/auth/... ./pkg/server/service/... ./pkg/provider/kubernetes/crd/...` e `make lint`.

## Critério de pronto
- Avisos de buffering ilimitado emitidos corretamente em Mirroring, Failover e ForwardAuth.
- Comportamento de `forwardAuth` (`failOpen`, `requestHeaders`, timeout, fix `d1939d44b`) e mirroring do Traefix 100% preservado.
- Testes unitários e `make lint` passam.
