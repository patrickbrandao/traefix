# 0041 — Support ML-DSA certificate key types in ACME resolvers

- **Status:** aplicada `9720c1f4f`
- **Tipo:** feature
- **Prioridade:** baixa
- **Upstream:** traefik/traefik (branch master) — commits `01c9b155c`
- **Aplica limpo:** não (arquivos em conflito: `docs/content/migrate/v3.md`)
- **Conflito com Traefix:** não (depende de `0037` para `lego/v5 >= v5.10` que expõe `certcrypto.MLDSA44/65/87`)

Depende de `0037` (`lego/v5` v5.10.3). Complemento opcional de testes mTLS: `#14102` (`3ee26d0e8`).

## O que mudou no oficial
- `pkg/provider/acme/account.go`: adiciona os casos `"MLDSA44"`, `"MLDSA65"` e `"MLDSA87"` em `GetKeyType` (retornando `certcrypto.MLDSA44`, `MLDSA65`, `MLDSA87`) e muda o nível de log de `Info` para `Warn` quando `keyType` é vazio ou inválido.
- `pkg/provider/acme/provider.go`: atualiza a tag `description` de `Configuration.KeyType`.
- `pkg/provider/acme/account_test.go`: testes unitários cobrindo os novos tipos de chave.
- Atualiza docs de referência ACME (`ref-acme.*`, `acme.md`, `configuration-options.md`, `migrate/v3.md`).

## Impacto no Traefix
- Os arquivos de código em `pkg/provider/acme/` (`account.go`, `provider.go`, `account_test.go`) aplicam **limpo**, apesar das alterações extensas do Traefix em `pkg/provider/acme/` (cluster ACME com `certStore` em Valkey/Redis, eleição por prioridade, renovação com lock `76bc1b84c`).
- Requer `lego/v5 >= v5.10.0` (task `0037`) para compilar os símbolos `certcrypto.MLDSA44/65/87`.
- Verificar na serialização/armazenamento de certificados do `certStore` (arquivos por domínio e Redis/Valkey) se chaves privadas ML-DSA (PKCS#8) são gravadas e recarregadas sem problemas.

## Plano de implementação
1. Aplicar `0037` (`lego/v5` v5.10.3 + fork `traefix-net` v0.65.0) antes desta task.
2. `git cherry-pick -x 01c9b155c` e resolver apenas o conflito em `docs/content/migrate/v3.md`.
3. Validar que `certStore` em disco e em Valkey/Redis do Traefix lida corretamente com chaves ML-DSA (ou acrescentar teste no `pkg/provider/acme/`).
4. Testes: `go test ./pkg/provider/acme/... ./pkg/cluster/...` e `make lint`.

## Critério de pronto
- `keyType` aceita `MLDSA44`, `MLDSA65` e `MLDSA87` em resolvers ACME; `certStore` local/Valkey do Traefix compatível.
- `go test ./pkg/provider/acme/...` e `make lint` passam.
