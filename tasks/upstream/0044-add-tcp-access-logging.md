# 0044 — Add TCP access logging

- **Status:** aplicada `210e8ef5b`
- **Tipo:** feature
- **Prioridade:** média
- **Upstream:** traefik/traefik#11998 — commits `80b1f12b3` (branch master)
- **Aplica limpo:** não (arquivos em conflito: `cmd/traefik/traefik.go`, `pkg/config/static/static_config.go`, `pkg/server/middleware/observability.go`, `pkg/server/router/tcp/manager.go`, `pkg/server/server_entrypoint_tcp.go`)
- **Conflito com Traefix:** não (conflitos textuais relevantes com malha TCP, fingerprint de conexões no entrypoint e `cmd/traefik/traefik.go`; a antiga rejeição em `tasks/upstream-prs/11998` era contra o rascunho antigo com logrus, que foi totalmente reescrito antes do merge no oficial)

Corresponde à task `tasks/upstream-prs/11998-feat-add-global-tcp-access-logging.md` (antes rejeitada no estado de draft antigo com `logrus`; a versão mergeada no oficial foi completamente reescrita usando o design oficial, sem `logrus`, com `pkg/server/tcpaccesslog/` e testes extensivos).

## O que mudou no oficial
Implementa access logging para conexões TCP (26 arquivos, +2777/-74):
- Novo pacote `pkg/server/tcpaccesslog/` (`entry.go`, `logger.go` e testes) + middleware `pkg/middlewares/tcp/accesslog/`.
- Configuração estática em `pkg/config/static/static_config.go` e `pkg/observability/types/logs.go`, wiring em `cmd/traefik/traefik.go`, `pkg/server/middleware/observability.go`, `pkg/server/router/tcp/{manager,postgres,router}.go`, `pkg/server/server_entrypoint_tcp.go` e `pkg/tcp/tls.go`.
- Testes de integração em `integration/tcp_test.go` e documentação em `logs-and-accesslogs.md` / `configuration-options.md`.

## Impacto no Traefix
- Os 5 arquivos em conflito estão no núcleo das extensões locais do Traefix:
  - `pkg/server/server_entrypoint_tcp.go`: captura de fingerprint de conexões (TCP SYN/JA4T/p0f, JA3/JA4, QUIC Initial, fase 1 `2a330ab02` e `9f480d2e7`), HTTP/3 com `traefix-quic-go`.
  - `pkg/server/router/tcp/manager.go`: encaminhamento de conexões TCP pela malha `cluster.mesh` (`e676035b6`) e integração com `0050` (`#14431` `readTimeout` no handshake TLS TCP).
  - `cmd/traefik/traefik.go` e `pkg/config/static/static_config.go`: `cluster`, `mesh`, `fingerprint`, `httpCache`, `coraza`, `labelPrefix`.
- **Cuidado especial:** ao integrar `tcpaccesslog` no `server_entrypoint_tcp.go` e `router/tcp/manager.go`, preservar rigorosamente o wrapper de conexão de fingerprint (para não mascarar `net.Conn` / `TCPConn` / metadados de SYN/TLS) e o encaminhamento TCP da malha entre peers/satélites.

## Plano de implementação
1. Aplicar `0018`, `0022` e `0050` (que também mexem em `router/tcp/manager.go` e `pkg/tcp/tls.go`) antes ou em coordenação com esta task.
2. `git cherry-pick -x 80b1f12b3` e resolver os 5 conflitos preservando integralmente:
   - Captura de fingerprint em `server_entrypoint_tcp.go` (garantindo que o wrapper de contagem/log de TCP não quebre `Unwrap` nem a inspeção do socket/TLS).
   - Encaminhamento da malha TCP em `pkg/server/router/tcp/manager.go`.
   - Campos estáticos locais em `pkg/config/static/static_config.go` e wiring em `cmd/traefik/traefik.go`.
3. Testes: `go test -race ./pkg/server/tcpaccesslog/... ./pkg/middlewares/tcp/accesslog/... ./pkg/server/router/tcp/... ./pkg/server/... ./pkg/fingerprint/... ./pkg/mesh/...` e `make lint`.
4. Atualizar `tasks/upstream-prs/11998-feat-add-global-tcp-access-logging.md` indicando que a versão final reescrita do upstream foi tratada nesta task.

## Critério de pronto
- TCP access logging funcional sem regressão em fingerprint (JA3/JA4/JA4T/p0f/QUIC) nem no roteamento TCP da malha.
- Todos os testes unitários dos pacotes afetados e `make lint` passam.
