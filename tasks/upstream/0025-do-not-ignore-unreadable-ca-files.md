# 0025 — Do not ignore unreadable CA files

- **Status:** aplicada `4f10bf723`
- **Tipo:** segurança
- **Prioridade:** alta
- **Upstream:** traefik/traefik#14430 — commits `91b05e57b` (branch v2.11); versão v3 no merge `a8b6f57c0`
- **Aplica limpo:** não (arquivos em conflito: `docs/content/migration/v2.md`, `pkg/provider/file/file.go`, `pkg/server/service/roundtripper_test.go`)
- **Conflito com Traefix:** não

## O que mudou no oficial
Em `pkg/provider/file/file.go`, introduz `readCA(ctx, ca)` para `clientAuth.caFiles` e `rootCAs`: quando o arquivo de CA não pode ser lido (diretório, erro de permissão, arquivo corrompido), em vez de logar e descartar a entrada (o que silenciosamente desabilitava mTLS ou rootCAs pinning!), retorna o valor original para que os consumidores (`tls.Manager`, `ServersTransport`) falhem de forma segura (**fail-closed**). Adiciona testes em `file_test.go`, `transport_test.go` (v3; `roundtripper_test.go` no v2) e `tlsmanager_test.go`.

## Impacto no Traefix
- `pkg/provider/file/file.go` e `file_test.go` foram alterados localmente pelo import `#14214` (`a6e5596a2`, reportar arquivos de certificado ausentes), que é complementar a este fix.
- Como `91b05e57b` veio de `v2.11`, ele referencia `docs/content/migration/v2.md` e `pkg/server/service/roundtripper_test.go` (que no v3 é `pkg/server/service/transport_test.go`).

## Plano de implementação
1. Não fazer cherry-pick direto de `91b05e57b` por causa dos caminhos v2. Extrair o diff da versão v3 a partir de `git diff a8b6f57c0^1 a8b6f57c0 -- pkg/provider/file/file.go pkg/provider/file/file_test.go pkg/server/service/transport_test.go pkg/tls/tlsmanager_test.go docs/content/migrate/v3.md`.
2. Aplicar `readCA` em `pkg/provider/file/file.go` preservando o comportamento de `#14214` (`a6e5596a2`) para certificados ausentes.
3. Testes: `go test ./pkg/provider/file/... ./pkg/server/service/... ./pkg/tls/...` e `make lint`.

## Critério de pronto
- CAs ilegíveis em `clientAuth.caFiles` e `rootCAs` não são mais ignoradas silenciosamente (fail-closed garantido).
- Comportamento de `#14214` preservado; testes de `file`, `service` e `tls` passam.
