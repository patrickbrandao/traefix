# 0029 — Fix panic when serving a nil default TLS certificate

- **Status:** aplicada `905df8ef8`
- **Tipo:** bugfix
- **Prioridade:** alta
- **Upstream:** traefik/traefik#14407 — commits `890e94e81` (branch v3.8)
- **Aplica limpo:** sim
- **Conflito com Traefix:** não

## O que mudou no oficial
Corrige um panic em `pkg/tls/certificate_store.go` quando o certificado TLS padrão (`DefaultCertificate`) é `nil` durante o atendimento de uma conexão TLS, com teste de regressão em `pkg/tls/tlsmanager_test.go`.

## Impacto no Traefix
- Aplica limpo; apenas `pkg/tls/tlsmanager_test.go` tinha alteração local (`2531051d8`, OCSP), sem conflito.
- Prioridade alta por evitar crash (panic) no caminho de handshake TLS em produção.

## Plano de implementação
1. `git cherry-pick -x 890e94e81`
2. Testes: `go test -race ./pkg/tls/...` e `make lint`.

## Critério de pronto
- Ausência de panic quando `DefaultCertificate` é `nil`.
- `go test -race ./pkg/tls/...` e `make lint` passam.
